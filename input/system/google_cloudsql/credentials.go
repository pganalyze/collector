package google_cloudsql

import (
	"encoding/json"
	"fmt"
	"os"

	"google.golang.org/api/option"
)

var credentialsTypes = map[string]option.CredentialsType{
	"service_account":              option.ServiceAccount,
	"authorized_user":              option.AuthorizedUser,
	"external_account":             option.ExternalAccount,
	"impersonated_service_account": option.ImpersonatedServiceAccount,
}

// credentialsFileOption returns a client option for the given credentials
// file, using the credentials type declared in the file, as a replacement for
// the deprecated option.WithCredentialsFile
func credentialsFileOption(filename string) (option.ClientOption, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("could not read GCP credentials file: %s", err)
	}
	var credentials struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &credentials); err != nil {
		return nil, fmt.Errorf("could not parse GCP credentials file %s: %s", filename, err)
	}
	credentialsType, ok := credentialsTypes[credentials.Type]
	if !ok {
		return nil, fmt.Errorf("unsupported credentials type %q in GCP credentials file %s (supported: service_account, authorized_user, external_account, impersonated_service_account)", credentials.Type, filename)
	}
	return option.WithAuthCredentialsFile(credentialsType, filename), nil
}
