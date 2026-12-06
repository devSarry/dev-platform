package provisioning

import (
	"context"
	"errors"
	"net/url"

	"app/renderer"
)

// cloudSQL renders Config Connector manifests for a database and user on the
// shared non-prod Cloud SQL instance, or on a dedicated instance for prod.
type cloudSQL struct {
	config Config
}

// NewCloudSQL builds the render-only Cloud SQL adapter.
func NewCloudSQL(config Config) Provisioner {
	return &cloudSQL{config: config}
}

// Provision renders the database and user manifests with a generated password.
func (c *cloudSQL) Provision(ctx context.Context, request Request) (Provisioned, error) {
	namespace, err := request.namespace()
	if err != nil {
		return Provisioned{}, err
	}
	if c.config.CloudSQLProject == "" {
		return Provisioned{}, errors.New("provisioning: CLOUDSQL_PROJECT or GCP_PROJECT is required")
	}

	database, err := identifier(namespace)
	if err != nil {
		return Provisioned{}, err
	}

	password, err := newPassword()
	if err != nil {
		return Provisioned{}, err
	}

	instance := c.config.CloudSQLInstance
	if request.tier() == "prod" {
		instance = namespace
	}

	objects := []any{}
	if request.tier() == "prod" {
		objects = append(objects, sqlInstanceManifest{
			APIVersion: "sql.cnrm.cloud.google.com/v1beta1",
			Kind:       "SQLInstance",
			Metadata: manifestMeta{
				Name:        namespace,
				Labels:      resourceLabels(request),
				Annotations: projectAnnotations(c.config.CloudSQLProject),
			},
			Spec: sqlInstanceSpec{
				Region:          c.config.CloudSQLRegion,
				DatabaseVersion: "POSTGRES_17",
				Settings: sqlInstanceSettings{
					Tier:             c.config.CloudSQLProdTier,
					AvailabilityType: "REGIONAL",
				},
			},
		})
	}

	objects = append(objects,
		sqlDatabaseManifest{
			APIVersion: "sql.cnrm.cloud.google.com/v1beta1",
			Kind:       "SQLDatabase",
			Metadata: manifestMeta{
				Name:        namespace,
				Labels:      resourceLabels(request),
				Annotations: projectAnnotations(c.config.CloudSQLProject),
			},
			Spec: sqlDatabaseSpec{
				Charset:     "UTF8",
				InstanceRef: reference{Name: instance},
				ResourceID:  database,
			},
		},
		sqlUserManifest{
			APIVersion: "sql.cnrm.cloud.google.com/v1beta1",
			Kind:       "SQLUser",
			Metadata: manifestMeta{
				Name:        namespace,
				Labels:      resourceLabels(request),
				Annotations: projectAnnotations(c.config.CloudSQLProject),
			},
			Spec: sqlUserSpec{
				InstanceRef: reference{Name: instance},
				ResourceID:  database,
				Password: sqlUserPassword{
					ValueFrom: secretKeyRefValue{
						SecretKeyRef: secretKeyRef{
							Name: namespace + "-database",
							Key:  "DB_PASSWORD",
						},
					},
				},
			},
		},
	)

	content, err := document(objects...)
	if err != nil {
		return Provisioned{}, err
	}

	hostPort := c.config.CloudSQLPrivateIP + ":5432"
	databaseURL := "postgres://" + url.UserPassword(database, password).String() + "@" + hostPort + "/" + database + "?sslmode=disable"

	return Provisioned{
		Env: map[string]string{
			"DB_CONNECTION": "pgsql",
			"DB_HOST":       c.config.CloudSQLPrivateIP,
			"DB_PORT":       "5432",
			"DB_DATABASE":   database,
			"DB_USERNAME":   database,
		},
		Secrets: map[string]string{
			"DB_PASSWORD":  password,
			"DATABASE_URL": databaseURL,
		},
		Manifests: renderer.Files{manifestPath(request, namespace, Database): content},
		Summary: map[string]string{
			"Engine":   "Cloud SQL for Postgres 17",
			"Project":  c.config.CloudSQLProject,
			"Instance": instance,
			"Database": database,
			"Username": database,
		},
	}, nil
}

// Rotate renders the same manifests with a new password; the SQLUser picks the
// new value up from the referenced Secret.
func (c *cloudSQL) Rotate(ctx context.Context, request Request) (Provisioned, error) {
	return c.Provision(ctx, request)
}

// Deprovision is a no-op: removing the manifests from Git deletes the resources.
func (c *cloudSQL) Deprovision(ctx context.Context, request Request) error {
	return nil
}

type reference struct {
	Name string `yaml:"name"`
}

type secretKeyRef struct {
	Name string `yaml:"name"`
	Key  string `yaml:"key"`
}

type sqlDatabaseManifest struct {
	APIVersion string          `yaml:"apiVersion"`
	Kind       string          `yaml:"kind"`
	Metadata   manifestMeta    `yaml:"metadata"`
	Spec       sqlDatabaseSpec `yaml:"spec"`
}

type sqlDatabaseSpec struct {
	// Cloud SQL Postgres only accepts UTF8 at creation time.
	Charset     string    `yaml:"charset,omitempty"`
	InstanceRef reference `yaml:"instanceRef"`
	ResourceID  string    `yaml:"resourceID"`
}

type sqlUserManifest struct {
	APIVersion string       `yaml:"apiVersion"`
	Kind       string       `yaml:"kind"`
	Metadata   manifestMeta `yaml:"metadata"`
	Spec       sqlUserSpec  `yaml:"spec"`
}

type sqlUserSpec struct {
	InstanceRef reference       `yaml:"instanceRef"`
	Password    sqlUserPassword `yaml:"password"`
	ResourceID  string          `yaml:"resourceID"`
}

type sqlUserPassword struct {
	// Config Connector reads the generated password through
	// password.valueFrom.secretKeyRef, not a literal value.
	ValueFrom secretKeyRefValue `yaml:"valueFrom"`
}

type secretKeyRefValue struct {
	SecretKeyRef secretKeyRef `yaml:"secretKeyRef"`
}

type sqlInstanceManifest struct {
	APIVersion string          `yaml:"apiVersion"`
	Kind       string          `yaml:"kind"`
	Metadata   manifestMeta    `yaml:"metadata"`
	Spec       sqlInstanceSpec `yaml:"spec"`
}

type sqlInstanceSpec struct {
	Region          string              `yaml:"region"`
	DatabaseVersion string              `yaml:"databaseVersion"`
	Settings        sqlInstanceSettings `yaml:"settings"`
}

type sqlInstanceSettings struct {
	Tier             string `yaml:"tier"`
	AvailabilityType string `yaml:"availabilityType"`
}
