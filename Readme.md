[简体中文](Readme-zh-CN.md)
# LightUploader

This lightweight uploader builds on MoeClub’s OneDriveUploader and gaowanliang’s LightUploader. This edition supports only global OneDrive and uses OpenList APIPages for OAuth authorization and refresh token retrieval. [MoeClub’s OneDriveUploader](https://github.com/MoeClub/OneList/tree/master/OneDriveUploader) · [gaowanliang’s LightUploader](https://github.com/gaowanliang/LightUploader)

## Features

- Support for uploading files and folders to specified directories, keeping the directory structure as it was before the upload.
- Supports the use of command parameters for external applications.
- Support for customising the upload chunk size.
- Supports multi-threaded uploads (multiple files at the same time).
- Support for dynamically adjusting the number of retries according to the file size.
- Supports skipping the existing files with the same name in the OneDrive.
- Support for real-time monitoring of upload progress via Telegram Bot, for easy monitoring of uploads when using fully automated download scripts.


## OneDrive authorization

1. Register your own app in Microsoft Entra. Add `https://openlistapi.atlas.moe/onedrive/callback` as a Web redirect URI and grant delegated Microsoft Graph permissions for `User.Read`, offline_access and Files.ReadWrite.All.
2. In [OAuth2.go](graph/net/http/OAuth2.go), replace `internationalClientID` with your application (client) ID (Client_ID) and `internationalClientSecret` with your client secret **Value**. Then build for Ubuntu x86_64 with Go 1.16 or later.

   ```bash
   CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=vendor -o LightUploader .
   ```

3. Open [OpenList APIPages](https://openlistapi.atlas.moe), select the global OneDrive option for your account, and turn off the option to use OpenList’s default credentials. Enter the Client_ID and Secret Value for the same app. After signing in, copy the **Refresh Token** displayed on the page.
4. Pass the refresh token to `-a`. LightUploader creates an account-named JSON configuration file in the current directory for subsequent uploads.

   ```bash
   ./LightUploader -a "Refresh_Code"
   ./LightUploader -c "account.json" -f "file-to-upload"
   ```

`LIGHTUPLOADER_ONEDRIVE_CLIENT_SECRET` is read whenever a token request is initiated for the international version of OneDrive. It is accessed during the initial `-a` (authentication) run, as well as whenever a token refresh is required for subsequent uploads. The application uses `os.Getenv` to retrieve this value from the current process's environment variables. If the value is non-empty, it replaces the `client_secret` sent to Microsoft for that specific request; if it is empty or unset, a built-in key is used instead. This process does not write to any environment variables, nor does it modify the system or current shell environment.
## Use
```c
Usage of LightUploader:
  -a string
        //OneDrive refresh token from OpenList APIPages.
  -b string
        //Set block size. [Unit: M; 5<=b<=60;] (default "10")
  -c string
        //Config file.

  -r string
        //Upload to reomte path.
  -l string
        // Software language
  -f string
        // *Necessary parameters, file or folder to upload
  -t string
        // Number of threads, number of files uploaded at the same time. Default: 3
  -to int
        // The timeout time of a single packet is 60s by default
  -tgbot string
        //Use the Telegram bot to monitor uploads in real time, here you need to fill in the access token of the bot, e.g. 123456789:xxxxxxxxxx, use double quotes to wrap it
  -uid string
        // Use the Telegram bot to monitor uploads in real time, here you need to fill in the recipient's userID, shaped like 123456789
  -m int
        // Select the mode, 0 is to replace the file with the same name in cloud drive, 1 is to skip, the default is 0
```

## Config
```jsonc
{
    "Drive":"OneDrive",
    // Authorisation tokens
    "RefreshToken": "1234564567890ABCDEF",
    // Maximum number of threads. (Number of simultaneous file uploads)
    "ThreadNum": 2,
    // Maximum upload chunk size. (The maximum chunk size for each file upload, it is recommended to reduce it if the network is not good. Unit: MB)
    "BlockSize": 10,
    // Use false for global OneDrive.
    "MainLand": false,
    //Software language
    "Language": "zh-CN",
    //timeout
    "TimeOut": 60,
    //Telegram Bot key
    "BotKey": "",
    //Telegram User ID
    "UserID": ""
}
```
Note that when a configuration file is used at the same time and the parameters in the configuration file are not the default values, the parameters in the configuration file will be used by default, and when parameters are entered on the command line, the parameters currently entered on the command line will be used and the parameters in the configuration file will be changed. That is, the parameters in the command line take precedence over the parameters in the configuration file and will change the parameters in the configuration file.

## Examples
```bash
# Some examples:

# Upload the mm00.jpg file from the same directory to the root of the OneDrive
LightUploader -c xxx.json -f "mm00.jpg"

# Upload the Download folder from the same directory to the root of the OneDrive
LightUploader -c xxx.json -f "Download" 

# Upload the Download folder from the same directory to the Test directory of the OneDrive
LightUploader -c xxx.json -f "Download" -r "Test"

# Upload the Download folder from the same directory to the root of the OneDrive, using 10 threads
LightUploader -c xxx.json -t 10 -f "Download" 

# Upload the download folder in the same directory to the root directory of onedrive, use 10 threads, and skip the file with the same name
LightUploader -c xxx.json -t 10 -f "Download" -m 1

# Upload the download folder in the same directory to the root directory of onedrive, use 10 threads, and set the timeout to 30 seconds
LightUploader -c xxx.json -t 10 -f "Download" -to 30

# Upload the Download folder from the same directory to the root of the OneDrive, using 10 threads, while using Telegram Bot to monitor the progress of the upload in real time
LightUploader -c xxx.json -t 10 -f "Download" -tgbot "123456:xxxxxxxx" -uid 123456789

# Upload the download folder in the same directory to the root directory of onedrive network disk, use 10 threads, and use the telegram BOT parameter loader in the configuration file to monitor the upload progress in real time (provided that the configuration file contains the parameters of telegram BOT)
LightUploader -c xxx.json -t 10 -f "Download" -tgbot "1"


# Upload the Download folder from the same directory to the root of the OneDrive, using 15 threads, and setting the chunk size to 20M
LightUploader -c xxx.json -t 15 -b 20 -f "Download" 
```

## Note

Returns 0 when there is no problem with the upload, which can be used as evidence of whether the upload has failed or not
