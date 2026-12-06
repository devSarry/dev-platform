package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(SyncTenantOnTenantCreated),
	laravel.Listen(SyncTenantOnApplicationCreated),
	laravel.Listen(SyncTenantOnApplicationSettingsUpdated),
	laravel.Listen(SyncTenantOnEnvironmentCreated),
	laravel.Listen(SyncTenantOnEnvironmentUpdated),
	laravel.Listen(SyncTenantOnEnvironmentDeleted),
	laravel.Listen(ProvisionResourceOnResourceRequested),
	laravel.Listen(DeployOnDeploymentCreated),
	laravel.Listen(SyncCommandRunOnCreated),
	laravel.Listen(NotifyOnEnvironmentCreated),
	laravel.Listen(NotifyOnEnvironmentUpdated),
	laravel.Listen(NotifyOnEnvironmentDeleted),
}
