package call

// Call is a utility struct used for simplifying logging and metrics throughout the codebase
type Call struct {
	// Env is the environment the app is running in
	// - ex. cc.Env returns "dev"
	Env string
	// Region is the AWS region the app is running in
	// - ex. cc.Region returns "us-east-1"
	Region string
}

// New returns the environment and region used by the service.
func New(appEnv, appRegion string) Call {
	return Call{Env: appEnv, Region: appRegion}
}
