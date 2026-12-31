package types

type ContextKey string

const AuthTokenContextKey ContextKey = "authToken"

// ClaimsContextKey holds the verified OIDC claims (map[string]any) of the caller.
const ClaimsContextKey ContextKey = "claims"

// GuardrailsCheckedContextKey holds the digest (string) of the messages the
// guardrails pre_call check already passed for this request.
const GuardrailsCheckedContextKey ContextKey = "guardrailsChecked"

// GuardrailsCheckedHeader carries that digest on the gateway's in-process
// /proxy call, so the same messages are not checked a second time.
const GuardrailsCheckedHeader = "X-Guardrails-Checked"
