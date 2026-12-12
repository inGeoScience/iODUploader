# LightUploader

萌咖大佬写了一个 [非常好的版本](https://github.com/MoeClub/OneList/tree/master/OneDriveUploader) ，可惜并没有开源，而且已经好久都没有更新了。这个项目作为从 [DownloadBot](https://github.com/gaowanliang/DownloadBot) 中独立出来的一个简易上传工具，旨在用更轻量化的方式让在各种平台都能快速的向各个网络硬盘上传数据。

- 支持 OneDrive 国际版, 个人版(家庭版)，世纪互联，Google Drive.
- 支持上传文件和文件夹到指定目录,并保持上传前的目录结构.
- 支持命令参数使用, 方便外部程序调用.
- 支持自定义上传分块大小.
- 支持多线程上传(多文件同时上传).
- 支持根据文件大小动态调整重试次数.
- 支持跳过网盘中已存在的同名文件.
- 支持通过Telegram Bot实时监控上传进度，方便使用全自动下载脚本时对上传的实时监控

## OneDrive 国际版授权

1. 打开 [OpenList 授权页](https://openlistapi.atlas.moe)，选择 OneDrive 国际版，关闭「使用 OpenList 提供的参数」，填写应用 ID `自己的Client_ID` 和对应的应用密钥。
2. 确认 Microsoft Entra 中该应用的 Web 回调地址为 `https://openlistapi.atlas.moe/onedrive/callback`，并已授予 Microsoft Graph 委托权限 `User.Read` 及 OneDrive 文件读写权限。
3. 在页面完成登录，复制「刷新令牌（Refresh Token）」并运行下列命令。程序会在当前目录生成以账户名命名的 JSON 文件。

```bash
./LightUploader -a "Refresh_Code"
./LightUploader -c "账户名.json" -f "待上传文件"
```

Go 1.16 或更高版本可编译 Ubuntu x86_64 二进制。

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=vendor -o LightUploader .
```

国际版首次授权和后续刷新均发送应用密钥。更换该应用的密钥后，可通过环境变量 `LIGHTUPLOADER_ONEDRIVE_CLIENT_SECRET` 覆盖内置值。由旧应用 ID 签发的令牌需要在新应用下重新获取。含授权码的回调 URL 仍可用 `-a` 传入，必须使用与该应用注册一致的回调地址。

个人版可加 `-v 1`。世纪互联继续使用其回调 URL 和 `-v 2`。Google Drive 使用 `-v 3`。

## 使用
```c
Usage of LightUploader:
  -a string
        // OneDrive 刷新令牌或含授权码的回调 URL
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
  -v int
        // 选择版本，其中0为 OneDrive 国际版，1为 OneDrive 个人版(家庭版)，2为 OneDrive 世纪互联，3为Google Drive，默认为0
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
    // 如果是中国版(世纪互联), 此项应为 true.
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