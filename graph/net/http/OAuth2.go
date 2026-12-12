package http

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/buger/jsonparser"
)

type Certificate struct {
	Drive        string      `json:"Drive"`
	RefreshToken string      `json:"RefreshToken"`
	ThreadNum    int         `json:"ThreadNum"`
	BlockSize    int         `json:"BlockSize"`
	MainLand     bool        `json:"MainLand"`
	Language     string      `json:"Language"`
	TimeOut      int         `json:"TimeOut"`
	BotKey       string      `json:"BotKey"`
	UserID       string      `json:"UserID"`
	Other        interface{} `json:"Other"`
}

var GraphURL = "https://graph.microsoft.com/v1.0/me/"
var TokenURL = "https://login.microsoftonline.com/common/oauth2/v2.0/token"
var Host = "login.microsoftonline.com"
var isCN = false
var mutex sync.Mutex
var oauthHTTPClient = &http.Client{Timeout: 30 * time.Second}

const (
	internationalClientID     = "自己的Client_ID"
	internationalClientSecret = "自己的Secret Value"
	internationalRedirectURI  = "https://openlistapi.atlas.moe/onedrive/callback"
	oneDriveScope             = "offline_access User.Read Files.ReadWrite.All"

	chinaClientID     = "4fbf37cf-dc83-4b60-b6c1-6230546e247b"
	chinaClientSecret = "y-L73QIBxO_UmJvOVw8YMlX~8B_h4D6zzT"
	chinaRedirectURI  = "http://localhost/onedrive-login"
)

func ChangeCNURL() {
	GraphURL = "https://microsoftgraph.chinacloudapi.cn/v1.0/me/"
	TokenURL = "https://login.chinacloudapi.cn/common/oauth2/v2.0/token"
	Host = "login.chinacloudapi.cn"
	isCN = true
	BaseURL = "https://microsoftgraph.chinacloudapi.cn/v1.0"
}
func NewPassCheck(credential string, ms int, lang string) (string, error) {
	form, err := initialTokenForm(credential)
	if err != nil {
		return "", err
	}
	token, err := requestToken(form)
	if err != nil {
		return "", err
	}
	if token.RefreshToken == "" {
		token.RefreshToken = form.Get("refresh_token")
	}
	if token.RefreshToken == "" {
		return "", fmt.Errorf("Microsoft did not return a OneDrive refresh token")
	}

	req, err := http.NewRequest(http.MethodGet, GraphURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	resp, err := oauthHTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("get OneDrive account: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get OneDrive account from Microsoft Graph: HTTP %d (check the app's delegated User.Read permission)", resp.StatusCode)
	}

	var profile struct {
		Mail              string `json:"mail"`
		UserPrincipalName string `json:"userPrincipalName"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return "", fmt.Errorf("decode OneDrive account: %w", err)
	}
	name := profile.Mail
	if ms == 1 || name == "" {
		name = profile.UserPrincipalName
	}
	if name == "" {
		name = profile.Mail
	}
	if name == "" || strings.ContainsAny(name, `/\`) {
		return "", fmt.Errorf("Microsoft Graph did not return a usable OneDrive account name")
	}

	path := "./" + name + ".json"
	info := Certificate{
		Drive:        "OneDrive",
		RefreshToken: token.RefreshToken,
		ThreadNum:    3,
		BlockSize:    10,
		MainLand:     isCN,
		Language:     lang,
		TimeOut:      60,
	}
	if err := saveCertificate(path, info); err != nil {
		return "", fmt.Errorf("save OneDrive configuration: %w", err)
	}
	return path, nil
}

type UserData struct {
	infoPath  string `json:"infoPath"`
	Thread    int    `json:"Thread"`
	BlockSize int    `json:"BlockSize"`
	Language  string `json:"Language"`
	TimeOut   int    `json:"TimeOut"`
	BotKey    string `json:"BotKey"`
	UserID    string `json:"UserID"`
}

var tempUserData UserData

// GetMyIDAndBearer is get microsoft ID and access Certificate
func GetMyIDAndBearer(infoPath string, Thread int, BlockSize int, Language string, TimeOut int, BotKey string, UserID string) (string, string) {
	MyID := ""
	Bearer := ""
	_, err := os.Stat(infoPath)
	tempUserData = UserData{
		infoPath:  infoPath,
		Thread:    Thread,
		BlockSize: BlockSize,
		Language:  Language,
		TimeOut:   TimeOut,
		BotKey:    BotKey,
		UserID:    UserID,
	}
	Bearer = refreshAccessToken(infoPath, Thread, BlockSize, Language, TimeOut, BotKey, UserID)
	url := GraphURL
	req, err := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+Bearer)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		// handle error
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)

	MyID, err = jsonparser.GetString(body, "id")
	if err != nil {
		log.Println(string(body))
		log.Panicln(err)
	}

	//os.Rename("info.json", mail+".json")
	// log.Println(MyID)

	return MyID, Bearer
}

func GetBearer() string {
	return refreshAccessToken(tempUserData.infoPath, tempUserData.Thread, tempUserData.BlockSize, tempUserData.Language, tempUserData.TimeOut, tempUserData.BotKey, tempUserData.UserID)
}

func initialTokenForm(credential string) (url.Values, error) {
	credential = strings.TrimSpace(credential)
	if credential == "" {
		return nil, fmt.Errorf("provide a OneDrive refresh token or OAuth callback URL")
	}
	if !strings.HasPrefix(credential, "https://") && !strings.HasPrefix(credential, "http://") {
		return refreshTokenForm(credential), nil
	}

	callback, err := url.Parse(credential)
	if err != nil {
		return nil, fmt.Errorf("invalid OneDrive callback URL")
	}
	query, err := url.ParseQuery(callback.RawQuery)
	if err != nil || query.Get("code") == "" {
		return nil, fmt.Errorf("OneDrive callback URL is missing a valid authorization code")
	}

	redirectURI := internationalRedirectURI
	if isCN {
		redirectURI = chinaRedirectURI
	}
	form := url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {query.Get("code")},
		"redirect_uri": {redirectURI},
	}
	if !isCN {
		form.Set("scope", oneDriveScope)
	}
	return form, nil
}

func refreshTokenForm(refreshToken string) url.Values {
	form := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
	}
	if isCN {
		form.Set("scope", oneDriveScope)
	}
	return form
}

type oneDriveTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ErrorCodes   []int  `json:"error_codes"`
}

func requestToken(form url.Values) (oneDriveTokenResponse, error) {
	clientID, clientSecret := internationalClientID, internationalClientSecret
	if isCN {
		clientID, clientSecret = chinaClientID, chinaClientSecret
	} else if secret := os.Getenv("LIGHTUPLOADER_ONEDRIVE_CLIENT_SECRET"); secret != "" {
		clientSecret = secret
	}
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)

	var token oneDriveTokenResponse
	req, err := http.NewRequest(http.MethodPost, TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return token, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Host = Host
	resp, err := oauthHTTPClient.Do(req)
	if err != nil {
		return token, fmt.Errorf("contact Microsoft token endpoint: %w", err)
	}
	defer resp.Body.Close()
	err = json.NewDecoder(resp.Body).Decode(&token)
	if resp.StatusCode != http.StatusOK {
		if len(token.ErrorCodes) > 0 {
			return token, fmt.Errorf("Microsoft rejected the OneDrive %s grant (HTTP %d, AADSTS %v)", form.Get("grant_type"), resp.StatusCode, token.ErrorCodes)
		}
		return token, fmt.Errorf("Microsoft rejected the OneDrive %s grant (HTTP %d)", form.Get("grant_type"), resp.StatusCode)
	}
	if err != nil {
		return token, fmt.Errorf("decode Microsoft token response: %w", err)
	}
	if token.AccessToken == "" {
		return token, fmt.Errorf("Microsoft did not return a OneDrive access token")
	}
	return token, nil
}

func refreshAccessToken(path string, Thread int, BlockSize int, Language string, TimeOut int, BotKey string, UserID string) string {
	mutex.Lock()
	defer mutex.Unlock()

	data, err := os.ReadFile(path)
	if err != nil {
		log.Panicln(err)
	}
	var info Certificate
	if err := json.Unmarshal(data, &info); err != nil {
		log.Panicln(err)
	}

	token, err := requestToken(refreshTokenForm(info.RefreshToken))
	if err != nil {
		log.Panicln(err)
	}
	if token.RefreshToken != "" {
		info.RefreshToken = token.RefreshToken
	}
	info.ThreadNum = Thread
	info.BlockSize = BlockSize
	info.Language = Language
	info.TimeOut = TimeOut
	info.BotKey = BotKey
	info.UserID = UserID
	if err := saveCertificate(path, info); err != nil {
		log.Panicln(err)
	}
	return token.AccessToken
}

func saveCertificate(path string, info Certificate) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".lightuploader-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(info)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
