# LightUploader

本项目是在萌咖的 OneDriveUploader 和 gaowanliang 的 LightUploader 基础上改进的轻量上传工具。本改进版仅支持 OneDrive 国际版，OAuth 授权和刷新令牌获取使用 OpenList APIPages。[萌咖的 OneDriveUploader](https://github.com/MoeClub/OneList/tree/master/OneDriveUploader) · [gaowanliang 的 LightUploader](https://github.com/gaowanliang/LightUploader)

- 支持上传文件和文件夹到指定目录,并保持上传前的目录结构.
- 支持命令参数使用, 方便外部程序调用.
- 支持自定义上传分块大小.
- 支持多线程上传(多文件同时上传).
- 支持根据文件大小动态调整重试次数.
- 支持跳过网盘中已存在的同名文件.
- 支持通过Telegram Bot实时监控上传进度，方便使用全自动下载脚本时对上传的实时监控

## OneDrive 国际版授权

1. 在 Microsoft Entra 中注册自己的应用，将 `https://openlistapi.atlas.moe/onedrive/callback` 添加为 Web 回调地址，并授予 Microsoft Graph 委托权限 `User.Read` 和 offline_access、Files.ReadWrite.All。
2. 在 [OAuth2.go](graph/net/http/OAuth2.go) 中，将 `internationalClientID` 替换为自己的应用程序（客户端）ID（Client_ID），将 `internationalClientSecret` 替换为自己的客户端密钥 **值（Secret Value）**。然后用 Go 1.16 或更高版本编译 Ubuntu x86_64 二进制。

   ```bash
   CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=vendor -o LightUploader .
   ```

3. 在 [OpenList APIPages](https://openlistapi.atlas.moe) 选择 OneDrive 国际版，关闭「使用 OpenList 提供的参数」，填入同一应用的 Client_ID 和 Secret Value。完成登录后，复制页面显示的「刷新令牌（Refresh Token）」。
4. 将刷新令牌传给 `-a`。程序会在当前目录生成以账户名命名的 JSON 文件，供后续上传使用。

   ```bash
   ./LightUploader -a "Refresh_Code"
   ./LightUploader -c "账户名.json" -f "待上传文件"
   ```

LIGHTUPLOADER_ONEDRIVE_CLIENT_SECRET 在 OneDrive 国际版每次发起令牌请求时读取。首次运行 -a 会读取，后续上传需要刷新令牌时也会重新读取。正式程序使用 os.Getenv 读取当前进程的环境变量。值非空时，只替换该次请求发送给微软的 client_secret；值为空或未设置时，使用内置密钥。整个过程不会写入环境变量，也不会修改系统或当前 shell 的环境。

## 使用
```c
Usage of LightUploader:
  -a string
        // OpenList APIPages 获取的 OneDrive 刷新令牌
  -b string
        // 自定义上传分块大小, 可以提高网络吞吐量, 受限于磁盘性能和网络速度.
  -c string
        // 配置文件路径

  -r string
        // 上传到网盘中的某个目录, 默认: 根目录
  -l string
        // 软件语言
  -f string
        // *必要参数, 要上传的文件或文件夹
  -t string
        // 线程数, 同时上传文件的个数. 默认: 3
  -to int
        //单个数据包超时时间，默认为60s
  -tgbot string
        //使用Telegram机器人实时监控上传，此处需填写机器人的access token，形如123456789:xxxxxxxxx，输入时需使用双引号包裹。当写入内容为“1”时，使用配置文件中的BotKey和UserID作为载入项
  -uid string
        // 使用Telegram机器人实时监控上传，此处需填写接收人的userID，形如123456789
  -m int
        // 选择模式，0为替换网盘中同名文件，1为跳过，默认为0
```

## 配置
```jsonc
{
    // 网盘类型
    "Drive":"OneDrive",
    // 授权令牌
    "RefreshToken": "1234564567890ABCDEF",
    // 最大线程数.(同时上传文件的数量)
    "ThreadNum": 2,
    // 最大上传分块大小.(每次上传文件的最大分块大小,网络不好建议调低. 单位:MB)
    "BlockSize": 10,
    // 国际版使用 false
    "MainLand": false,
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
LightUploader -c xxx.json -f "mm00.jpg"

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录
LightUploader -c xxx.json -f "Download" 

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘Test目录中
LightUploader -c xxx.json -f "Download" -r "Test"

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录中, 使用 10 线程
LightUploader -c xxx.json -t 10 -f "Download" 

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录中, 使用 10 线程，并跳过同名文件
LightUploader -c xxx.json -t 10 -f "Download" -m 1

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录中, 使用 10 线程，同时设置超时时间为30秒
LightUploader -c xxx.json -t 10 -f "Download" -to 30

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录中, 使用 10 线程，同时使用 Telegram Bot 实时监控上传进度
LightUploader -c xxx.json -t 10 -f "Download" -tgbot "123456:xxxxxxxx" -uid 123456789

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录中, 使用 10 线程，同时使用配置文件中的 Telegram Bot 参数载入程序实时监控上传进度（前提是配置文件中含有Telegram Bot 的参数）
LightUploader -c xxx.json -t 10 -f "Download" -tgbot "1"

# 将同目录下的 Download 文件夹上传到 OneDrive 网盘根目录中, 使用 15 线程, 并设置分块大小为 20M
LightUploader -c xxx.json -t 15 -b 20 -f "Download" 

```

## 注意
当上传未出现问题，返回0，可作为上传是否失败的凭证
