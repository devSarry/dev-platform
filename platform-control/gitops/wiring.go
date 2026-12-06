package gitops

import (
	"bytes"
	"sort"

	"gopkg.in/yaml.v3"

	"app/renderer"
)

type tenantRepository struct {
	Slug       string
	Repository Repository
}

type fluxMeta struct {
	Name      string `yaml:"name"`
	Namespace string `yaml:"namespace"`
}

type fluxGitRepositoryManifest struct {
	APIVersion string                `yaml:"apiVersion"`
	Kind       string                `yaml:"kind"`
	Metadata   fluxMeta              `yaml:"metadata"`
	Spec       fluxGitRepositorySpec `yaml:"spec"`
}

type fluxGitRepositorySpec struct {
	Interval string     `yaml:"interval"`
	URL      string     `yaml:"url"`
	Ref      fluxGitRef `yaml:"ref"`
}

type fluxGitRef struct {
	Branch string `yaml:"branch"`
}

type fluxKustomizationManifest struct {
	APIVersion string                `yaml:"apiVersion"`
	Kind       string                `yaml:"kind"`
	Metadata   fluxMeta              `yaml:"metadata"`
	Spec       fluxKustomizationSpec `yaml:"spec"`
}

type fluxKustomizationSpec struct {
	Interval  string                     `yaml:"interval"`
	Path      string                     `yaml:"path"`
	Prune     bool                       `yaml:"prune"`
	SourceRef fluxKustomizationSourceRef `yaml:"sourceRef"`
}

type fluxKustomizationSourceRef struct {
	Kind string `yaml:"kind"`
	Name string `yaml:"name"`
}

// platformTenantsFiles renders the Flux wiring that points at every tenant's
// deploy repository.
func platformTenantsFiles(tenants []tenantRepository, cluster string) (renderer.Files, error) {
	files := renderer.Files{}
	resources := []string{}

	for _, tenant := range tenants {
		content, err := yamlDocument(
			fluxGitRepositoryManifest{
				APIVersion: "source.toolkit.fluxcd.io/v1",
				Kind:       "GitRepository",
				Metadata:   fluxMeta{Name: tenant.Repository.Name, Namespace: "flux-system"},
				Spec: fluxGitRepositorySpec{
					Interval: "1m",
					URL:      tenant.Repository.ClusterURL,
					Ref:      fluxGitRef{Branch: "main"},
				},
			},
			fluxKustomizationManifest{
				APIVersion: "kustomize.toolkit.fluxcd.io/v1",
				Kind:       "Kustomization",
				Metadata:   fluxMeta{Name: "tenant-" + tenant.Slug, Namespace: "flux-system"},
				Spec: fluxKustomizationSpec{
					Interval:  "1m",
					Path:      "./clusters/" + cluster,
					Prune:     true,
					SourceRef: fluxKustomizationSourceRef{Kind: "GitRepository", Name: tenant.Repository.Name},
				},
			},
		)
		if err != nil {
			return nil, err
		}

		name := tenant.Slug + ".yaml"
		files["clusters/"+cluster+"/"+name] = content
		resources = append(resources, name)
	}

	sort.Strings(resources)
	kustomization, err := kustomizationContent(resources)
	if err != nil {
		return nil, err
	}
	files["clusters/"+cluster+"/kustomization.yaml"] = kustomization

	return files, nil
}

func yamlDocument(objects ...any) ([]byte, error) {
	output := append([]byte{}, headerBytes...)
	for i, object := range objects {
		if i > 0 {
			output = append(output, []byte("---\n")...)
		}
		body, err := marshalYAML(object)
		if err != nil {
			return nil, err
		}
		output = append(output, body...)
	}

	return output, nil
}

func marshalYAML(value any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := yaml.NewEncoder(&buffer)
	encoder.SetIndent(2)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}
