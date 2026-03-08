package config

import "fmt"

// Environment constants
const (
	EnvLocal = "local"
	EnvTest  = "test"
	EnvProd  = "prod"
)

// Default base URLs per environment
var envBaseURLs = map[string]string{
	EnvLocal: "http://127.0.0.1",
	EnvTest:  "https://apiv2-test.emil.de",
	EnvProd:  "https://apiv2.emil.de",
}

// Local ports per service (only used for local environment)
var localPorts = map[string]string{
	"authservice":                  "5026",
	"tenantservice":                "5020",
	"accountservice":               "5010",
	"insuranceservice":             "5012",
	"documentservice":              "5030",
	"customerservice":              "5040",
	"billingservice":               "5014",
	"notificationservice":          "5016",
	"partnerservice":               "5018",
	"processmanager":               "5022",
	"numbergenerator":              "5024",
	"translationservice":           "5028",
	"policy-administration-service": "5032",
	"settingservice":               "5034",
	"taskservice":                  "5036",
	"commentingservice":            "5038",
	"commissionservice":            "5042",
	"webhookservice":               "5044",
	"actionservice":                "5046",
	"changelogservice":             "5048",
	"paymentservice":               "5050",
	"claimservice":                 "5052",
	"accountingservice":            "5054",
	"discountservice":              "5056",
	"dunningservice":               "5058",
	"gdvservice":                   "5060",
	"migrationservice":             "5062",
	"publicapi":                    "5064",
	"productsyncservice":           "5066",
	"riskzoneservice":              "5068",
}

// DefaultBaseURL returns the default base URL for an environment
func DefaultBaseURL(env string) (string, error) {
	url, ok := envBaseURLs[env]
	if !ok {
		return "", fmt.Errorf("unknown environment %q (valid: local, test, prod)", env)
	}
	return url, nil
}

// ServiceBaseURL returns the full base URL for a service, accounting for environment.
// Local uses per-service ports; test/prod use the base URL directly.
func ServiceBaseURL(env, baseURL, serviceName string) string {
	if env == EnvLocal {
		if port, ok := localPorts[serviceName]; ok {
			return fmt.Sprintf("%s:%s", baseURL, port)
		}
	}
	// Remote environments: single domain, path-based routing
	return baseURL
}

// ValidEnvironments returns the list of valid environment names
func ValidEnvironments() []string {
	return []string{EnvLocal, EnvTest, EnvProd}
}
