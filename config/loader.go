package config

// import "os"

// // Load configuration with environment-specific .env files
// func Load() (*Config, error) {

// }

// // Validate ensures all required fields are set based on environment
// func (c *Config) Validate() error {

// }

// // Clear sensitive environment variables after loading
// func (c *Config) clearSensitiveEnvVars() {
// 	sensitiveVars := []string{
// 		"JWT_SECRET",
// 		"DATABASE_URL",
// 		"AUTH_DATABASE_URL",
// 		"RECIPE_DATABASE_URL",
// 	}

// 	for _, v := range sensitiveVars {
// 		os.Unsetenv(v)
// 	}
// }

// // IsDevelopment returns true if running in development
// func (c *Config) IsDevelopment() bool {
// 	return c.Environment == "development"
// }

// // IsPRoduction returns true if running in production
// func (c *Config) IsProduction() bool {
// 	return c.Environment == "production"
// }
