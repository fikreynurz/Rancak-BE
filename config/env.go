package config

import "os"

// LookupEnv is a wrapper around os.LookupEnv to allow for testing
var LookupEnv = os.LookupEnv
