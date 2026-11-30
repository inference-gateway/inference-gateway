package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	yaml "gopkg.in/yaml.v3"
)

// The example Keycloak CRs are also the manifests hack/ applies, and neither CI
// nor the agent sandbox has a cluster to apply them against. These tests verify
// them offline against the v2beta1 schemas of the CRDs the task files install,
// from the upstream CRD source at the Keycloak version pinned in
// examples/auth/keycloak/kubernetes/Taskfile.yaml (hack/Taskfile.yml pins the
// same version):
//
//	https://raw.githubusercontent.com/keycloak/keycloak-k8s-resources/26.8.2/kubernetes/keycloaks.k8s.keycloak.org-v1.yml
//	https://raw.githubusercontent.com/keycloak/keycloak-k8s-resources/26.8.2/kubernetes/keycloakrealmimports.k8s.keycloak.org-v1.yml
//
// There, v2beta1 is the served + storage version while v2alpha1 is flagged as
// deprecated with deprecationWarning "Please migrate to v2beta1", so the
// example CRs must use apiVersion k8s.keycloak.org/v2beta1 and only fields the
// v2beta1 schema defines. When adding or changing CR fields, verify them
// against the CRD schema of the pinned version, then update the allow-lists
// and the verified version below.
const (
	keycloakExamplesVerifiedCRDVersion = "26.8.2"
	keycloakExampleAPIVersion          = "k8s.keycloak.org/v2beta1"
)

// Dotted spec paths allowed by the v2beta1 schema at 26.8.2; a trailing .*
// marks a free-form map (e.g. resource names under resources.requests), whose
// descendants this check does not inspect.
var keycloakExampleAllowedSpecPaths = map[string]map[string]bool{
	"Keycloak": {
		"instances": true, "startOptimized": true,
		"ingress": true, "ingress.enabled": true,
		"db": true, "db.vendor": true, "db.host": true, "db.database": true,
		"db.usernameSecret": true, "db.usernameSecret.name": true, "db.usernameSecret.key": true,
		"db.passwordSecret": true, "db.passwordSecret.name": true, "db.passwordSecret.key": true,
		"http": true, "http.httpEnabled": true, "http.httpPort": true, "http.httpsPort": true, "http.tlsSecret": true,
		"httpManagement": true, "httpManagement.port": true,
		"hostname": true, "hostname.hostname": true, "hostname.strict": true,
		"resources":          true,
		"resources.requests": true, "resources.requests.*": true,
		"resources.limits": true, "resources.limits.*": true,
	},
	"KeycloakRealmImport": {
		"keycloakCRName": true,
		"realm":          true,
		"realm.realm":    true, "realm.enabled": true, "realm.registrationAllowed": true,
		"realm.displayName": true, "realm.displayNameHtml": true,
		"realm.clients":          true,
		"realm.clients.clientId": true, "realm.clients.enabled": true, "realm.clients.protocol": true,
		"realm.clients.standardFlowEnabled": true, "realm.clients.implicitFlowEnabled": true,
		"realm.clients.directAccessGrantsEnabled": true, "realm.clients.serviceAccountsEnabled": true,
		"realm.clients.publicClient": true, "realm.clients.clientAuthenticatorType": true, "realm.clients.secret": true,
		"realm.clients.protocolMappers":                true,
		"realm.clients.protocolMappers.name":           true,
		"realm.clients.protocolMappers.protocol":       true,
		"realm.clients.protocolMappers.protocolMapper": true,
		"realm.clients.protocolMappers.config":         true,
		"realm.clients.protocolMappers.config.*":       true,
	},
}

func TestKeycloakExampleCRsUseV2Beta1(t *testing.T) {
	for file, doc := range loadKeycloakExampleCRs(t) {
		kind, _ := doc["kind"].(string)
		if isKeycloakExampleCRKind(kind) {
			apiVersion, _ := doc["apiVersion"].(string)
			if apiVersion != keycloakExampleAPIVersion {
				t.Errorf("%s: apiVersion %q must be %q: the operator CRDs mark v2alpha1 deprecated and v2beta1 is the storage version", file, apiVersion, keycloakExampleAPIVersion)
			}
			continue
		}
		switch kind {
		case "Certificate", "Secret":
			// Supporting manifests, not Keycloak CRs.
		default:
			t.Errorf("%s: unexpected kind %q: extend these checks for it", file, kind)
		}
	}
}

func TestKeycloakExampleCRFieldsExistInV2Beta1Schema(t *testing.T) {
	for file, doc := range loadKeycloakExampleCRs(t) {
		kind, _ := doc["kind"].(string)
		if !isKeycloakExampleCRKind(kind) {
			continue // apiVersion is checked by TestKeycloakExampleCRsUseV2Beta1
		}
		var violations []string
		walkKeycloakSpecPaths(doc["spec"], "", keycloakExampleAllowedSpecPaths[kind], &violations)
		for _, v := range violations {
			t.Errorf("%s: spec field %q is not defined in the v2beta1 %s schema: verify it against the CRD source, then extend keycloakExampleAllowedSpecPaths", file, v, kind)
		}
	}
}

func TestKeycloakExampleVerificationMatchesPinnedCRDVersion(t *testing.T) {
	for _, taskfile := range []string{
		filepath.Join("..", "examples", "auth", "keycloak", "kubernetes", "Taskfile.yaml"),
		filepath.Join("..", "hack", "Taskfile.yml"),
	} {
		pinned := taskfileVar(t, taskfile, "KEYCLOAK_VERSION")
		if pinned != keycloakExamplesVerifiedCRDVersion {
			t.Errorf("%s: KEYCLOAK_VERSION is %q, but the example CRs were verified against %q: re-verify their fields against the CRDs of the new version and update keycloakExampleAllowedSpecPaths", taskfile, pinned, keycloakExamplesVerifiedCRDVersion)
		}
	}
}

// loadKeycloakExampleCRs parses every YAML under
// examples/auth/keycloak/kubernetes/keycloak/, the directory applied by both
// task files, keyed by file path.
func loadKeycloakExampleCRs(t *testing.T) map[string]map[string]any {
	t.Helper()
	dir := filepath.Join("..", "examples", "auth", "keycloak", "kubernetes", "keycloak")
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		t.Fatalf("glob %s: %v", dir, err)
	}
	if len(files) == 0 {
		t.Fatalf("no example CR files found under %s: the tests moved and this check must follow them", dir)
	}
	docs := make(map[string]map[string]any, len(files))
	for _, file := range files {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		var doc map[string]any
		if err := yaml.Unmarshal(b, &doc); err != nil {
			t.Fatalf("parse %s: %v", file, err)
		}
		docs[file] = doc
	}
	return docs
}

func isKeycloakExampleCRKind(kind string) bool {
	_, ok := keycloakExampleAllowedSpecPaths[kind]
	return ok
}

// taskfileVar returns a top-level var from a Taskfile. Tests run with the
// package directory as working directory, hence the .. in the callers' paths.
func taskfileVar(t *testing.T, path, name string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var taskfile map[string]any
	if err := yaml.Unmarshal(b, &taskfile); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	vars, _ := taskfile["vars"].(map[string]any)
	value, _ := vars[name].(string)
	if value == "" {
		t.Fatalf("%s: var %s not found", path, name)
	}
	return value
}

// walkKeycloakSpecPaths collects dotted paths of every field under a CR spec
// and reports the ones the v2beta1 schema does not allow.
func walkKeycloakSpecPaths(node any, prefix string, allowed map[string]bool, violations *[]string) {
	switch n := node.(type) {
	case map[string]any:
		for key, val := range n {
			path := key
			if prefix != "" {
				path = prefix + "." + key
			}
			if allowed[path+".*"] || parentIsFreeFormMap(allowed, path) {
				continue
			}
			if allowed[path] {
				walkKeycloakSpecPaths(val, path, allowed, violations)
			} else {
				*violations = append(*violations, path)
			}
		}
	case []any:
		for _, el := range n {
			walkKeycloakSpecPaths(el, prefix, allowed, violations)
		}
	}
}

func parentIsFreeFormMap(allowed map[string]bool, path string) bool {
	for i := strings.LastIndex(path, "."); i > 0; i = strings.LastIndex(path[:i], ".") {
		if allowed[path[:i]+".*"] {
			return true
		}
	}
	return false
}
