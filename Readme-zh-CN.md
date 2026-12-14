# iODUploader

本项目是在萌咖[OneDriveUploader](https://github.com/MoeClub/OneList/tree/master/OneDriveUploader)和gaowanliang[LightUploader](https://github.com/gaowanliang/LightUploader)基础上改进的轻量上传工具。

本改进版仅支持OneDrive国际版，支持使用自己的app registration。

- 支持上传文件和文件夹到指定目录,并保持上传前的目录结构.
- 支持命令参数使用, 方便外部程序调用.
- 支持自定义上传分块大小.
- 支持多线程上传(多文件同时上传).
- 支持根据文件大小动态调整重试次数.
- 支持跳过网盘中已存在的同名文件.

## OneDrive 国际版授权

1. 在 Azure 的 App Registration 中创建应用注册，将 `http://localhost/onedrive-login` 添加为 Web 回调地址，并授予 Microsoft Graph 委托权限 `User.Read`、`offline_access` 和 `Files.ReadWrite.All`。
2. 在[OAuth2.go](graph/net/http/OAuth2.go)中，将 `internationalClientID` 替换为自己的应用程序（客户端）ID（Client_ID），将 `internationalClientSecret` 替换为自己的客户端密钥 **值（Secret Value）**。然后用Go 1.16或更高版本编译二进制。

   ```bash
   CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=vendor -o iODUploader .
   ```

3. 使用 `http://localhost/onedrive-login` 作为授权请求的回调地址，通过下面的链接登录，完成登录后复制包含 `http://localhost` 的完整回调 URL。需要替换为自己的客户端ID
   ```bash
   https://login.microsoftonline.com/common/oauth2/v2.0/authorize?client_id=自己的客户端ID&response_type=code&redirect_uri=http://localhost/onedrive-login&response_mode=query&scope=offline_access%20User.Read%20Files.ReadWrite.All
   ```
4. 将完整回调 URL 或刷新令牌传给 `-a`。程序会在当前目录生成以账户名命名的 JSON 文件，供后续上传使用。

   ```bash
   ./iODUploader -a "http://localhost/onedrive-login?code=AUTHORIZATION_CODE"
   ```

设置环境变量 `IODUPLOADER_ONEDRIVE_CLIENT_SECRET` 可覆盖编译时设置的客户端密钥。程序在每次请求令牌时读取该变量。

## 使用
```c
Usage of iODUploader:
  -a string
        // OneDrive 刷新令牌或包含 code 的完整回调 URL
  -b int
        // 自定义上传分块大小, 可以提高网络吞吐量, 受限于磁盘性能和网络速度.
  -c string
        // 配置文件路径

  -r string
        // 上传到网盘中的某个目录, 默认: 根目录
  -l string
        // 软件语言
  -f string
        // *必要参数, 要上传的文件或文件夹
  -t int
        // 线程数, 同时上传文件的个数. 默认: 3
  -to int
        //单个数据包超时时间，默认为60s
  -tgbot string
        //使用Telegram机器人实时监控上传，此处需填写机器人的access token，形如123456789:xxxxxxxxx，输入时需使用双引号包裹。当写入内容为“1”时，使用配置文件中的BotKey和UserID作为载入项
  -uid string
        // 使用Telegram机器人实时监控上传，此处需填写接收人的userID，形如123456789
  -v int
        // 国际版账户类型，0 为企业版，1 为个人版，默认为 0
  -m int
        // 选择模式，0为替换网盘中同名文件，1为跳过，默认为0
```

## 配置

旧版 OneDrive 国际版 JSON 配置可直接使用。

```jsonc
{
    // 授权令牌
    "RefreshToken": "1234564567890ABCDEF",
    // 最大线程数.(同时上传文件的数量)
    "ThreadNum": 2,
    // 最大上传分块大小.(每次上传文件的最大分块大小,网络不好建议调低. 单位:MB)
    "BlockSize": 10,
    //软件语言
    "Language": "zh-CN",
    //超时时间
    "TimeOut": 60,
    //Telegram Bot的key
    "BotKey": "",
    //Telegram 用户ID
    "UserID": ""
}
```
注意，当同时使用配置文件，并且配置文件中的参数不为默认值时，默认将使用配置文件中的参数，当在命令行中输入参数时，会使用当前在命令行中输入的参数，并改变配置文件中的参数。即命令行中的参数优先级高于配置文件中的参数，并会改变配置文件中的参数.

## 示例
```bash
# 一些示例:

# 将同目录下的 mm00.jpg 文件上传到 OneDrive 网盘根目录
iODUploader -c xxx.json -f "mm00.jpg"

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录
iODUploader -c xxx.json -f "Download" 

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘Test目录中
iODUploader -c xxx.json -f "Download" -r "Test"

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录中, 使用 10 线程
iODUploader -c xxx.json -t 10 -f "Download" 

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录中, 使用 10 线程，并跳过同名文件
iODUploader -c xxx.json -t 10 -f "Download" -m 1

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录中, 使用 10 线程，同时设置超时时间为30秒
iODUploader -c xxx.json -t 10 -f "Download" -to 30

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录中, 使用 10 线程，同时使用 Telegram Bot 实时监控上传进度
iODUploader -c xxx.json -t 10 -f "Download" -tgbot "123456:xxxxxxxx" -uid 123456789

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录中, 使用 10 线程，同时使用配置文件中的 Telegram Bot 参数载入程序实时监控上传进度（前提是配置文件中含有Telegram Bot 的参数）
iODUploader -c xxx.json -t 10 -f "Download" -tgbot "1"

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录中, 使用 15 线程, 并设置分块大小为 20M
iODUploader -c xxx.json -t 15 -b 20 -f "Download" 

```

## 注意
当上传未出现问题，返回0，可作为上传是否失败的凭证
