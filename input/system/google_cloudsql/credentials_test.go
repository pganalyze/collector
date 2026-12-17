package google_cloudsql

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCredentialsFileOption(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		expectError bool
	}{
		{"service account", `{"type": "service_account", "project_id": "p"}`, false},
		{"authorized user", `{"type": "authorized_user"}`, false},
		{"external account", `{"type": "external_account"}`, false},
		{"impersonated service account", `{"type": "impersonated_service_account"}`, false},
		{"unknown type", `{"type": "something_else"}`, true},
		{"missing type", `{"project_id": "p"}`, true},
		{"not JSON", `not json`, true},
	}
	for _, test := range tests {
		filename := filepath.Join(t.TempDir(), "credentials.json")
		if err := os.WriteFile(filename, []byte(test.content), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := credentialsFileOption(filename)
		if (err != nil) != test.expectError {
			t.Errorf("%s: expected error %v, got %v", test.name, test.expectError, err)
		}
	}

	if _, err := credentialsFileOption(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Errorf("expected error for missing file")
	}
}
