package observability

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	corev1client "k8s.io/client-go/kubernetes/typed/core/v1"
	"k8s.io/client-go/rest"
	clientfake "k8s.io/client-go/rest/fake"
)

func TestKubernetesLogsMergesFiltersAndParsesLevels(t *testing.T) {
	reader := &kubernetesLogs{client: newLogsClientset([]corev1.Pod{
		logPod("payments-api-00001-deployment-abc", "payments-api-00001"),
		logPod("payments-api-00002-deployment-def", "payments-api-00002"),
	}, map[string]string{
		"payments-api-00001-deployment-abc/app": `2026-12-06T10:00:02.000000000Z {"level":"info","msg":"listening"}
2026-12-06T10:00:05.000000000Z ERROR: payment failed`,
		"payments-api-00001-deployment-abc/queue-proxy": `2026-12-06T10:00:01.000000000Z GET / 200`,
		"payments-api-00002-deployment-def/app": `2026-12-06T10:00:03.000000000Z {"severity":"WARNING","message":"slow"}
2026-12-06T10:00:04.000000000Z INFO request handled`,
	})}

	since := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	until := time.Date(2026, 12, 6, 10, 0, 10, 0, time.UTC)

	lines, err := reader.Query(context.Background(), LogQuery{
		Namespace: "payments-payments-api-dev",
		Since:     since,
		Until:     until,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 4 {
		t.Fatalf("got %d lines, want 4 (queue-proxy excluded): %+v", len(lines), lines)
	}
	if lines[0].Time != time.Date(2026, 12, 6, 10, 0, 2, 0, time.UTC) ||
		lines[3].Time != time.Date(2026, 12, 6, 10, 0, 5, 0, time.UTC) {
		t.Fatalf("lines are not sorted oldest first: %+v", lines)
	}
	if lines[0].Process != "web" || lines[0].Revision != "payments-api-00001" || lines[0].Container != "app" {
		t.Errorf("unexpected first line metadata: %+v", lines[0])
	}
	if lines[0].Level != "info" || lines[1].Level != "warn" || lines[2].Level != "info" || lines[3].Level != "error" {
		t.Errorf("unexpected levels: %q %q %q %q", lines[0].Level, lines[1].Level, lines[2].Level, lines[3].Level)
	}

	system, err := reader.Query(context.Background(), LogQuery{
		Namespace:     "payments-payments-api-dev",
		Since:         since,
		Until:         until,
		IncludeSystem: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(system) != 5 || system[0].Container != "queue-proxy" {
		t.Fatalf("expected the queue-proxy line with IncludeSystem: %+v", system)
	}

	filtered, err := reader.Query(context.Background(), LogQuery{
		Namespace: "payments-payments-api-dev",
		Since:     since,
		Until:     until,
		Contains:  "PAYMENT",
		Level:     "error",
		Process:   "web",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered) != 1 || !strings.Contains(filtered[0].Message, "payment failed") {
		t.Fatalf("unexpected filtered lines: %+v", filtered)
	}

	recent, err := reader.Query(context.Background(), LogQuery{
		Namespace: "payments-payments-api-dev",
		Since:     time.Date(2026, 12, 6, 10, 0, 3, 500_000_000, time.UTC),
		Until:     until,
		Limit:     2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 2 || !strings.Contains(recent[1].Message, "payment failed") {
		t.Fatalf("limit did not keep the newest lines: %+v", recent)
	}
}

func logPod(name, revision string) corev1.Pod {
	return corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:   name,
			Labels: map[string]string{"app.kubernetes.io/component": "web", "serving.knative.dev/revision": revision},
		},
		Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: "app"}, {Name: "queue-proxy"}}},
	}
}

type logsClientset struct {
	kubernetes.Interface
	core *logsCoreV1
}

func newLogsClientset(pods []corev1.Pod, bodies map[string]string) *logsClientset {
	return &logsClientset{core: &logsCoreV1{pods: &logsPods{pods: pods, bodies: bodies}}}
}

func (c *logsClientset) CoreV1() corev1client.CoreV1Interface {
	return c.core
}

type logsCoreV1 struct {
	corev1client.CoreV1Interface
	pods *logsPods
}

func (c *logsCoreV1) Pods(namespace string) corev1client.PodInterface {
	c.pods.namespace = namespace

	return c.pods
}

type logsPods struct {
	corev1client.PodInterface
	namespace string
	pods      []corev1.Pod
	bodies    map[string]string
}

func (p *logsPods) List(context.Context, metav1.ListOptions) (*corev1.PodList, error) {
	return &corev1.PodList{Items: p.pods}, nil
}

func (p *logsPods) GetLogs(name string, options *corev1.PodLogOptions) *rest.Request {
	body := p.bodies[name+"/"+options.Container]
	client := &clientfake.RESTClient{
		Client: clientfake.CreateHTTPClient(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/plain"}},
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		}),
		NegotiatedSerializer: scheme.Codecs.WithoutConversion(),
		GroupVersion:         schema.GroupVersion{Version: "v1"},
		VersionedAPIPath:     fmt.Sprintf("/api/v1/namespaces/%s/pods/%s/log", p.namespace, name),
	}

	return client.Request()
}

func TestKubernetesLogsFoldsDotnetContinuationLines(t *testing.T) {
	reader := &kubernetesLogs{client: newLogsClientset([]corev1.Pod{
		logPod("payments-api-00001-deployment-abc", "payments-api-00001"),
	}, map[string]string{
		"payments-api-00001-deployment-abc/app": `2026-12-06T10:00:01.100000000Z info: Microsoft.AspNetCore.Hosting.Diagnostics[1]
2026-12-06T10:00:01.101000000Z       Request starting HTTP/1.1 GET /
2026-12-06T10:00:01.102000000Z       Request finished HTTP/1.1 GET / - 200 - 0.0650ms
2026-12-06T10:00:02.200000000Z warn: Configuration fallback used
2026-12-06T10:00:02.201000000Z       DATABASE_URL was not set; using the local value`,
	})}

	lines, err := reader.Query(context.Background(), LogQuery{
		Namespace: "payments-payments-api-dev",
		Since:     time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC),
		Until:     time.Date(2026, 12, 6, 10, 0, 3, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("got %d folded entries, want 2: %+v", len(lines), lines)
	}

	first := lines[0]
	if first.Time != time.Date(2026, 12, 6, 10, 0, 1, 100_000_000, time.UTC) {
		t.Errorf("first entry time is %v, want the header timestamp", first.Time)
	}
	if first.Level != "info" || strings.Count(first.Message, "\n") != 2 {
		t.Errorf("unexpected first entry: %+v", first)
	}
	if !strings.Contains(first.Message, "Request finished") {
		t.Errorf("continuation lines were not folded: %q", first.Message)
	}

	second := lines[1]
	if second.Time != time.Date(2026, 12, 6, 10, 0, 2, 200_000_000, time.UTC) {
		t.Errorf("second entry time is %v, want the header timestamp", second.Time)
	}
	if second.Level != "warn" || !strings.Contains(second.Message, "DATABASE_URL") {
		t.Errorf("unexpected second entry: %+v", second)
	}
	if first.Time == second.Time {
		t.Error("folded entries kept the same timestamp")
	}
}

func TestKubernetesLogsFoldsPythonTracebacks(t *testing.T) {
	reader := &kubernetesLogs{client: newLogsClientset([]corev1.Pod{
		logPod("hello-django-00003-deployment-abc", "hello-django-00003"),
	}, map[string]string{
		"hello-django-00003-deployment-abc/app": `2026-12-06T10:00:01.001000000Z Traceback (most recent call last):
2026-12-06T10:00:01.002000000Z   File "/app/views.py", line 10, in handler
2026-12-06T10:00:01.003000000Z     raise ValueError("bad")
2026-12-06T10:00:01.004000000Z ValueError: bad
2026-12-06T10:00:01.005000000Z INFO recovered after traceback`,
	})}

	lines, err := reader.Query(context.Background(), LogQuery{
		Namespace: "sandbox-hello-django-dev",
		Since:     time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC),
		Until:     time.Date(2026, 12, 6, 10, 0, 2, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("got %d entries, want 2: %+v", len(lines), lines)
	}
	if lines[0].Time != time.Date(2026, 12, 6, 10, 0, 1, 1_000_000, time.UTC) {
		t.Errorf("traceback time is %v, want the header timestamp", lines[0].Time)
	}
	if strings.Count(lines[0].Message, "\n") != 3 ||
		!strings.HasSuffix(lines[0].Message, "ValueError: bad") {
		t.Errorf("traceback was not folded completely: %q", lines[0].Message)
	}
	if lines[0].Level != "" {
		t.Errorf("traceback level is %q, want empty", lines[0].Level)
	}
	if lines[1].Level != "info" || lines[1].Message != "INFO recovered after traceback" {
		t.Errorf("unexpected following entry: %+v", lines[1])
	}

	filtered, err := reader.Query(context.Background(), LogQuery{
		Namespace: "sandbox-hello-django-dev",
		Since:     time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC),
		Until:     time.Date(2026, 12, 6, 10, 0, 2, 0, time.UTC),
		Contains:  "ValueError",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered) != 1 || !strings.Contains(filtered[0].Message, "raise ValueError") {
		t.Fatalf("search did not match the folded traceback: %+v", filtered)
	}
}
