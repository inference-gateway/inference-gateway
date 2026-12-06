package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	assert "github.com/stretchr/testify/assert"

	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	constants "github.com/inference-gateway/inference-gateway/providers/constants"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

const (
	testVideoJobID        = "gen_abc123"
	testVideoColonJobID   = "gen:abc123"
	testVideoProviderID   = "elevenlabs:gen_abc123"
	testVideoMixedCaseID  = "ElevenLabs:gen_abc123"
	testVideoLocalID      = "local:gen_abc123"
	testVideoUpperLocalID = "LOCAL:gen_abc123"
	testVideoUnknownID    = "acme:gen_abc123"
	testVideoColonID      = "mirelo:gen:abc123"
	testVideoNoJobID      = "elevenlabs:"
	testVideoRetrieveURL  = "/v1/videos/any?provider="
)

// TestParseVideoID pins the gateway video id format: a local or registered
// provider prefix is split off, anything else stays part of the upstream id.
func TestParseVideoID(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want videoID
	}{
		{"provider prefix", testVideoProviderID, videoID{provider: constants.ElevenlabsID, job: testVideoJobID}},
		{"provider prefix is case-insensitive", testVideoMixedCaseID, videoID{provider: constants.ElevenlabsID, job: testVideoJobID}},
		{"local prefix", testVideoLocalID, videoID{provider: types.Local, job: testVideoJobID}},
		{"local prefix is case-sensitive", testVideoUpperLocalID, videoID{job: testVideoUpperLocalID}},
		{"unknown prefix stays in the upstream id", testVideoUnknownID, videoID{job: testVideoUnknownID}},
		{"upstream id containing the separator", testVideoColonID, videoID{provider: constants.MireloID, job: testVideoColonJobID}},
		{"no prefix", testVideoJobID, videoID{job: testVideoJobID}},
		{"empty id", "", videoID{}},
		{"provider prefix with an empty upstream id", testVideoNoJobID, videoID{provider: constants.ElevenlabsID}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseVideoID(tt.raw)
			assert.Equal(t, tt.want, got)
			if got.provider != "" {
				assert.Equal(t, got, parseVideoID(got.String()), "String must render an id parseVideoID reads back")
			}
		})
	}
}

// TestVideoIDString pins the ids clients see on the wire.
func TestVideoIDString(t *testing.T) {
	assert.Equal(t, testVideoProviderID, videoID{provider: constants.ElevenlabsID, job: testVideoJobID}.String())
	assert.Equal(t, testVideoLocalID, videoID{provider: types.Local, job: testVideoJobID}.String())
	assert.Equal(t, testVideoColonID, videoID{provider: constants.MireloID, job: testVideoColonJobID}.String())
}

// TestResolveVideoJobID pins the routing rule on top of the parsed id: an
// explicit ?provider= wins over the prefix, and an id naming no provider or
// carrying no upstream id is refused with its client-facing message.
func TestResolveVideoJobID(t *testing.T) {
	router := &RouterImpl{logger: logger.NewNoopLogger()}

	tests := []struct {
		name          string
		raw           string
		queryProvider types.Provider
		want          videoID
		wantMsg       string
	}{
		{"prefix names the provider", testVideoProviderID, "", videoID{provider: constants.ElevenlabsID, job: testVideoJobID}, ""},
		{"?provider= wins over the prefix", testVideoProviderID, constants.MireloID, videoID{provider: constants.MireloID, job: testVideoJobID}, ""},
		{"?provider= keeps an unknown prefix in the upstream id", testVideoUnknownID, constants.ElevenlabsID, videoID{provider: constants.ElevenlabsID, job: testVideoUnknownID}, ""},
		{"no provider anywhere", testVideoUnknownID, "", videoID{}, videoProviderUnknownMessage},
		{"empty upstream id", testVideoNoJobID, "", videoID{}, videoIDRequiredMessage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, testVideoRetrieveURL+string(tt.queryProvider), nil)

			got, msg := router.resolveVideoJobID(req, parseVideoID(tt.raw))

			assert.Equal(t, tt.wantMsg, msg)
			assert.Equal(t, tt.want, got)
		})
	}
}
