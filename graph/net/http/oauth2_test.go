package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

type oauthRoundTripper func(*http.Request) (*http.Response, error)

func (f oauthRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestOneDriveInternationalRefreshTokenSetupAndRotation(t *testing.T) {
	const secretEnv = "IODUPLOADER_ONEDRIVE_CLIENT_SECRET"
	oldSecret, hadSecret := os.LookupEnv(secretEnv)
	if err := os.Unsetenv(secretEnv); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		var err error
		if hadSecret {
			err = os.Setenv(secretEnv, oldSecret)
		} else {
			err = os.Unsetenv(secretEnv)
		}
		if err != nil {
			t.Error(err)
		}
	})
	const overrideSecret = "test-override"
	inputToken := "initial+token%25&value=/"
	rotatedToken := "rotated+token%25&value=/"
	requests := make(chan string, 2)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/common/oauth2/v2.0/token":
			if err := r.ParseForm(); err != nil {
				t.Error(err)
				http.Error(w, "invalid form", http.StatusBadRequest)
				return
			}
			form := r.PostForm
			wantSecret := internationalClientSecret
			if form.Get("refresh_token") == rotatedToken {
				wantSecret = overrideSecret
			}
			if r.Method != http.MethodPost ||
				r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" ||
				form.Get("client_id") != internationalClientID ||
				form.Get("client_secret") != wantSecret ||
				form.Get("grant_type") != "refresh_token" || form.Get("code") != "" ||
				form.Get("redirect_uri") != "" {
				t.Error("the token request did not use the international application and refresh grant")
			}
			requests <- form.Get("refresh_token")
			if form.Get("refresh_token") == inputToken {
				fmt.Fprintf(w, `{"access_token":"setup-access","refresh_token":%q}`, rotatedToken)
			} else {
				fmt.Fprint(w, `{"access_token":"upload-access"}`)
			}
		case "/v1.0/me/":
			if r.Header.Get("Authorization") != "Bearer setup-access" {
				t.Error("Graph did not receive the access token returned by the refresh grant")
			}
			fmt.Fprint(w, `{"mail":null,"userPrincipalName":"upload@example.org"}`)
		default:
			http.NotFound(w, r)
		}
	})

	oldClient := oauthHTTPClient
	oauthHTTPClient = &http.Client{Transport: oauthRoundTripper(func(r *http.Request) (*http.Response, error) {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, r)
		return response.Result(), nil
	})}
	defer func() { oauthHTTPClient = oldClient }()

	dir := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(oldDir); err != nil {
			t.Error(err)
		}
	}()

	path, err := NewPassCheck(inputToken, false, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	if path != "./upload@example.org.json" || <-requests != inputToken {
		t.Fatal("setup did not use the original token or produce the account configuration")
	}
	if err := os.Setenv(secretEnv, overrideSecret); err != nil {
		t.Fatal(err)
	}
	if bearer := refreshAccessToken(path, 5, 10, "zh-CN", 60, "", ""); bearer != "upload-access" {
		t.Fatal("subsequent refresh did not return the access token")
	}
	if <-requests != rotatedToken {
		t.Fatal("subsequent refresh did not use the rotated refresh token")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var saved Certificate
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.RefreshToken != rotatedToken || saved.ThreadNum != 5 {
		t.Fatal("the saved configuration lost the refresh token or upload settings")
	}
	mode, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode.Mode().Perm() != 0600 {
		t.Fatalf("configuration mode is %o, want 0600", mode.Mode().Perm())
	}
}

func TestOneDriveInternationalAuthorizationCodeCallback(t *testing.T) {
	const callbackURI = "http://localhost/onedrive-login"
	form, err := initialTokenForm(callbackURI + "?code=A%2BB%26C%3D&state=example")
	if err != nil {
		t.Fatal(err)
	}
	if form.Get("grant_type") != "authorization_code" ||
		form.Get("code") != "A+B&C=" ||
		form.Get("redirect_uri") != callbackURI {
		t.Fatal("callback did not produce the configured authorization code grant")
	}
}

func TestLoadCertificateLegacyConfiguration(t *testing.T) {
	cases := []struct {
		name      string
		data      string
		wantError bool
	}{
		{"current", `{"RefreshToken":"test-token"}`, false},
		{"international", `{"Drive":"OneDrive","MainLand":false,"RefreshToken":"test-token"}`, false},
		{"21Vianet", `{"Drive":"OneDrive","MainLand":true,"RefreshToken":"test-token"}`, true},
		{"Google Drive", `{"Drive":"GoogleDrive","RefreshToken":"test-token"}`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
				t.Fatal(err)
			}
			info, err := LoadCertificate(path)
			if (err != nil) != tc.wantError {
				t.Fatalf("LoadCertificate error = %v, want error: %t", err, tc.wantError)
			}
			if !tc.wantError && info.RefreshToken != "test-token" {
				t.Fatal("the legacy OneDrive refresh token was not loaded")
			}
		})
	}
}
