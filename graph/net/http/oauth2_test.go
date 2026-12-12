package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

type oauthRoundTripper func(*http.Request) (*http.Response, error)

func (f oauthRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestOneDriveInternationalRefreshTokenSetupAndRotation(t *testing.T) {
	const secretEnv = "LIGHTUPLOADER_ONEDRIVE_CLIENT_SECRET"
	oldSecret, hadSecret := os.LookupEnv(secretEnv)
	if err := os.Unsetenv(secretEnv); err != nil {
		t.Fatal(err)
	}
	if hadSecret {
		t.Cleanup(func() {
			if err := os.Setenv(secretEnv, oldSecret); err != nil {
				t.Error(err)
			}
		})
	}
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
			if r.Method != http.MethodPost ||
				r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" ||
				form.Get("client_id") != internationalClientID ||
				form.Get("client_secret") != internationalClientSecret ||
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

	path, err := NewPassCheck(inputToken, 0, "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	if path != "./upload@example.org.json" || <-requests != inputToken {
		t.Fatal("setup did not use the original token or produce the account configuration")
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
	form, err := initialTokenForm(internationalRedirectURI + "?code=A%2BB%26C%3D&state=example")
	if err != nil {
		t.Fatal(err)
	}
	if form.Get("grant_type") != "authorization_code" ||
		form.Get("code") != "A+B&C=" ||
		form.Get("redirect_uri") != internationalRedirectURI {
		t.Fatal("callback did not produce the configured authorization code grant")
	}
}
