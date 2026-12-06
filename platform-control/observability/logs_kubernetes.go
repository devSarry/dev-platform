package observability

import (
	"bufio"
	"context"
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"app/cluster"
)

const defaultLogLimit = 500

var (
	levelPrefix     = regexp.MustCompile(`(?i)^\s*(?:\[)?(trace|debug|info|notice|warn(?:ing)?|err(?:or)?|critical|fatal|panic)(?:\])?\s*[:\-]?\s`)
	appTimePrefix   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}`)
	tracebackMarker = "Traceback (most recent call last):"
)

type kubernetesLogs struct {
	config cluster.Config

	once   sync.Once
	client kubernetes.Interface
	err    error
}

// NewKubernetesLogs reads pod logs directly from the cluster. Pods scaled to
// zero have no logs; a history-keeping adapter (Cloud Logging) comes later.
func NewKubernetesLogs(config cluster.Config) Logs {
	return &kubernetesLogs{config: config}
}

func (k *kubernetesLogs) Query(ctx context.Context, query LogQuery) ([]LogLine, error) {
	client, err := k.clientset()
	if err != nil {
		return nil, err
	}

	pods, err := client.CoreV1().Pods(query.Namespace).List(ctx, metav1.ListOptions{LabelSelector: query.Selector})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return []LogLine{}, nil
		}

		return nil, err
	}

	limit := query.Limit
	if limit <= 0 {
		limit = defaultLogLimit
	}

	lines := []LogLine{}
	for _, pod := range pods.Items {
		for _, container := range pod.Spec.Containers {
			if !query.IncludeSystem && isSystemContainer(container.Name) {
				continue
			}

			options := &corev1.PodLogOptions{Container: container.Name, Timestamps: true}
			if !query.Since.IsZero() {
				options.SinceTime = &metav1.Time{Time: query.Since}
			}
			tail := int64(limit)
			options.TailLines = &tail

			stream, err := client.CoreV1().Pods(query.Namespace).GetLogs(pod.Name, options).Stream(ctx)
			if err != nil {
				if apierrors.IsNotFound(err) || apierrors.IsBadRequest(err) {
					continue
				}

				return nil, err
			}

			scanner := bufio.NewScanner(stream)
			scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
			entries := []LogLine{}
			for scanner.Scan() {
				line := parseLogLine(scanner.Text(), pod, container.Name)
				if len(entries) > 0 && isContinuation(line.Message, entries[len(entries)-1].Message) {
					entries[len(entries)-1].Message += "\n" + line.Message
					continue
				}
				entries = append(entries, line)
			}
			scanErr := scanner.Err()
			stream.Close()
			if scanErr != nil {
				return nil, scanErr
			}
			for _, line := range entries {
				if matchesLogQuery(line, query) {
					lines = append(lines, line)
				}
			}
		}
	}

	sort.SliceStable(lines, func(i, j int) bool { return lines[i].Time.Before(lines[j].Time) })
	if len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}

	return lines, nil
}

func (k *kubernetesLogs) clientset() (kubernetes.Interface, error) {
	if k.client != nil {
		return k.client, nil
	}

	k.once.Do(func() {
		config, err := k.config.RESTConfig()
		if err != nil {
			k.err = err
			return
		}

		k.client, k.err = kubernetes.NewForConfig(config)
	})

	return k.client, k.err
}

func parseLogLine(raw string, pod corev1.Pod, container string) LogLine {
	line := LogLine{
		Pod:       pod.Name,
		Container: container,
		Process:   pod.Labels["app.kubernetes.io/component"],
		Revision:  pod.Labels["serving.knative.dev/revision"],
	}

	timestamp, message, found := strings.Cut(raw, " ")
	if found {
		if parsed, err := time.Parse(time.RFC3339Nano, timestamp); err == nil {
			line.Time = parsed
			line.Message = message
		}
	}
	if line.Message == "" {
		line.Message = raw
	}

	line.Level = parseLevel(line.Message)

	return line
}

func parseLevel(message string) string {
	trimmed := strings.TrimSpace(message)
	if strings.HasPrefix(trimmed, "{") {
		var fields map[string]any
		if json.Unmarshal([]byte(trimmed), &fields) == nil {
			for _, key := range []string{"level", "severity", "levelname", "loglevel", "log.level"} {
				if value, ok := fields[key].(string); ok && value != "" {
					return normalizeLevel(value)
				}
			}
		}
	}

	if match := levelPrefix.FindStringSubmatch(trimmed); match != nil {
		return normalizeLevel(match[1])
	}

	return ""
}

func normalizeLevel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "trace":
		return "trace"
	case "debug":
		return "debug"
	case "info", "notice", "information":
		return "info"
	case "warn", "warning":
		return "warn"
	case "error", "err", "critical", "fatal", "panic", "emergency", "alert":
		return "error"
	default:
		return ""
	}
}

// isContinuation folds console output that belongs to the preceding log
// entry. .NET and Python write indented detail lines without repeating the
// level header, and Python traceback frames can end with an unindented
// exception line.
func isContinuation(message, previous string) bool {
	if message == "" || strings.HasPrefix(message, " ") || strings.HasPrefix(message, "\t") {
		return true
	}
	if strings.Contains(previous, tracebackMarker) && !isLogHeader(message) {
		return true
	}

	return false
}

func isLogHeader(message string) bool {
	trimmed := strings.TrimSpace(message)
	if trimmed == "" {
		return false
	}

	return strings.HasPrefix(trimmed, "{") ||
		levelPrefix.MatchString(trimmed) ||
		appTimePrefix.MatchString(trimmed)
}

func matchesLogQuery(line LogLine, query LogQuery) bool {
	if !query.Since.IsZero() && line.Time.Before(query.Since) {
		return false
	}
	if !query.Until.IsZero() && line.Time.After(query.Until) {
		return false
	}
	if query.Process != "" && line.Process != query.Process {
		return false
	}
	if query.Level != "" && line.Level != query.Level {
		return false
	}
	if query.Contains != "" && !strings.Contains(strings.ToLower(line.Message), strings.ToLower(query.Contains)) {
		return false
	}

	return true
}

func isSystemContainer(name string) bool {
	lower := strings.ToLower(name)

	return lower == "queue-proxy" || strings.Contains(lower, "proxy") || lower == "istio-init"
}
