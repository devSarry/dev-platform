package provisioning

import (
	"context"
	"errors"

	"app/renderer"
)

// cloudBucket renders a GCS bucket plus the IAM binding for the environment's
// Workload Identity service account.
type cloudBucket struct {
	config Config
}

// NewCloudBucket builds the render-only GCS adapter.
func NewCloudBucket(config Config) Provisioner {
	return &cloudBucket{config: config}
}

// Provision renders the bucket and IAMPolicyMember manifests.
func (b *cloudBucket) Provision(ctx context.Context, request Request) (Provisioned, error) {
	namespace, err := request.namespace()
	if err != nil {
		return Provisioned{}, err
	}
	if b.config.GCPProject == "" {
		return Provisioned{}, errors.New("provisioning: GCP_PROJECT is required")
	}

	name, err := bucketName(namespace)
	if err != nil {
		return Provisioned{}, err
	}

	member := "serviceAccount:" + namespace + "@" + b.config.GCPProject + ".iam.gserviceaccount.com"
	content, err := document(
		storageBucketManifest{
			APIVersion: "storage.cnrm.cloud.google.com/v1beta1",
			Kind:       "StorageBucket",
			Metadata: manifestMeta{
				Name:        name,
				Labels:      resourceLabels(request),
				Annotations: projectAnnotations(b.config.GCPProject),
			},
			Spec: storageBucketSpec{
				Location:                 b.config.GCSLocation,
				UniformBucketLevelAccess: true,
			},
		},
		iamPolicyMemberManifest{
			APIVersion: "iam.cnrm.cloud.google.com/v1beta1",
			Kind:       "IAMPolicyMember",
			Metadata: manifestMeta{
				Name:        name,
				Labels:      resourceLabels(request),
				Annotations: projectAnnotations(b.config.GCPProject),
			},
			Spec: iamPolicyMemberSpec{
				Member: member,
				Role:   "roles/storage.objectAdmin",
				ResourceRef: iamResourceRef{
					APIVersion: "storage.cnrm.cloud.google.com/v1beta1",
					Kind:       "StorageBucket",
					Name:       name,
				},
			},
		},
	)
	if err != nil {
		return Provisioned{}, err
	}

	return Provisioned{
		Env: map[string]string{
			"STORAGE_BUCKET":       name,
			"GOOGLE_CLOUD_PROJECT": b.config.GCPProject,
		},
		Secrets: map[string]string{},
		Manifests: renderer.Files{
			manifestPath(request, namespace, Bucket): content,
		},
		Summary: map[string]string{
			"Provider": "Google Cloud Storage",
			"Bucket":   name,
			"Location": b.config.GCSLocation,
			"Member":   member,
		},
	}, nil
}

// Rotate re-renders provisioning. Bucket access uses Workload Identity, so
// there are no keys to rotate.
func (b *cloudBucket) Rotate(ctx context.Context, request Request) (Provisioned, error) {
	return b.Provision(ctx, request)
}

// Deprovision is a no-op: removing the manifests from Git deletes the bucket.
func (b *cloudBucket) Deprovision(ctx context.Context, request Request) error {
	return nil
}

type storageBucketManifest struct {
	APIVersion string            `yaml:"apiVersion"`
	Kind       string            `yaml:"kind"`
	Metadata   manifestMeta      `yaml:"metadata"`
	Spec       storageBucketSpec `yaml:"spec"`
}

type storageBucketSpec struct {
	Location                 string `yaml:"location,omitempty"`
	UniformBucketLevelAccess bool   `yaml:"uniformBucketLevelAccess"`
}

type iamPolicyMemberManifest struct {
	APIVersion string              `yaml:"apiVersion"`
	Kind       string              `yaml:"kind"`
	Metadata   manifestMeta        `yaml:"metadata"`
	Spec       iamPolicyMemberSpec `yaml:"spec"`
}

type iamPolicyMemberSpec struct {
	Member      string         `yaml:"member"`
	Role        string         `yaml:"role"`
	ResourceRef iamResourceRef `yaml:"resourceRef"`
}

type iamResourceRef struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Name       string `yaml:"name"`
}
