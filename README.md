# 瞬贴

[![CI](https://github.com/kjakzxaj/ShunTie/actions/workflows/ci.yml/badge.svg)](https://github.com/kjakzxaj/ShunTie/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/kjakzxaj/ShunTie)](https://github.com/kjakzxaj/ShunTie/blob/main/go.mod)
[![License: MIT](https://img.shields.io/github/license/kjakzxaj/ShunTie)](https://github.com/kjakzxaj/ShunTie/blob/main/LICENSE)

清爽的 Windows 剪贴板历史工具。托盘常驻，用快捷键呼出圆角浮层，边搜边贴。历史只存在本机，不登录、不上云、无遥测。

需要 64 位 Windows 10 或 Windows 11，以及 Microsoft Edge WebView2 运行时（较新的系统一般已自带）。

## 安装

1. 把 `ShunTie.exe` 放到你希望长期保留的目录（例如自己建的工具文件夹），双击运行。
2. 双击后会打开历史面板，并在托盘给出提示。任务栏右下角会出现「瞬贴」图标（有时在「显示隐藏的图标」里）。
3. 若已经在运行，再次双击会唤出已有实例的面板，而不会再开一份进程。
4. 若弹出错误框（例如缺少 WebView2），请按提示安装 [Microsoft Edge WebView2 运行时](https://go.microsoft.com/fwlink/p/?LinkId=2124703)，再重新打开本程序。
5. 可在设置中打开「开机自启」。开机自启时不会自动弹出面板，需要按快捷键或点击托盘图标。

程序未经代码签名。Windows 智能应用控制或 SmartScreen 可能会拦住未签名程序。若被拦截，可在提示中选择仍要运行，或在资源管理器中右键 `ShunTie.exe` → 属性 → 勾选「解除锁定」后再打开。请不要为了使用本程序而关闭整个智能应用控制。

## 快捷键

- 打开或关闭历史面板：默认 **Ctrl+Shift+V**，可在设置中修改。不会占用系统自带的 **Win+V**。
- 面板内直接输入即可搜索。
- **方向键** 选择条目。**单击**某条仅写入系统剪贴板，面板保持打开，你可到任意位置用 **Ctrl+V** 粘贴。**Enter** 仍将该条粘贴到打开面板前正在使用的窗口，并关闭面板。
- **Delete** 删除当前条目，**Esc** 关闭面板。点击面板外侧也会关闭。

## 用法

打开面板时应能看到搜索框和列表（没有记录时会显示「还没有记录」），而不只是一块深色圆角空框。若界面暂时读不到已保存的历史，会显示「无法读取历史」并提供重试，而不会把已有记录显示成空库。复制文本或图片后，再打开面板，最新一条会出现在最上面；若面板已经打开，新复制也会马上出现。如果先复制再打开程序，启动后也会把当时剪贴板里的内容记入历史（仍遵守下方的隐私跳过规则）。图片显示缩略图，文本显示预览。可以把常用条目固定，避免被自动清理。右上角垃圾桶会清空**未固定**的记录；已固定的条目需单独删除。

托盘图标：左键打开面板，右键可进入设置、开关开机自启，或退出。如果双击 exe 时看起来没有窗口，先看任务栏右下角（含隐藏图标），或按默认快捷键 Ctrl+Shift+V。

可执行文件已写入 Windows 资源图标（`RT_GROUP_ICON`），资源管理器、任务栏和窗口标题栏会显示「瞬贴」图标。托盘图标仍由程序在运行时从嵌入的 `assets/icon.ico` 加载。

## 数据存在哪里

全部位于当前用户目录下的 `%AppData%\ShunTie\`：

- `settings.json`：快捷键、历史条数上限、开机自启、是否忽略密码框。
- `history.db`：剪贴板历史（文本全文、图片及缩略图、固定状态和时间）。
- `shuntie.log`：启动与错误日志，便于排查无法打开、闪退，或剪贴板无法记录（不会写入剪贴板本文）。
- `selftest.log`：运行自检程序时写入的步骤结果。
- `webview\`：WebView2 的本地缓存，不含剪贴板内容。

界面通过本机回环地址（127.0.0.1）加载，不会出网。

默认最多保存 1000 条（可在设置里改，范围 20–2000）。如果以前的设置里仍是旧默认 200，升级后会自动改为 1000；你在设置里另行指定的数量会保留。超出时先删最旧的未固定记录；已固定的条目不会因超限被删。

同一内容再次复制时，只会更新这条记录的时间，不会重复占一条。

## 隐私

瞬贴不登录、不上云、不做遥测，也不会把历史发到网络。

以下内容默认不会写入历史：

- 应用程序通过系统格式明确声明不要进入剪贴板历史的内容（`ExcludeClipboardContentFromMonitorProcessing`，或 `CanIncludeInClipboardHistory` 为 0）。这项始终生效。
- 来自密码框（例如带密码样式的编辑框）以及常见密码管理器窗口的复制。可在设置中关闭此项。

这项防护不能覆盖所有情况。部分浏览器网页里的密码框可能仍会被记录。请不要把瞬贴当作密码保险柜使用。

同时带有文本和位图预览的复制（例如从办公软件或网页复制文字）会按文本保存。

## 从源码构建

在已安装 Go 的环境中：

```bash
./build.sh
```

构建脚本会先用 [goversioninfo](https://github.com/josephspurrier/goversioninfo) 根据 `versioninfo.json` 和 `assets/icon.ico` 生成 `rsrc_windows_amd64.syso`（含版本信息和多尺寸图标资源），再交叉编译 64 位 Windows GUI 程序 `dist/ShunTie.exe`，以及控制台自检程序 `dist/ShunTieSelfTest.exe`。图标源为 `assets/icon-256.png`，可用 `python3 scripts/gen_icon.py` 重新生成 16/20/24/32/48/64/256 的 ICO。

## 校验

当前构建的 SHA-256 写在 `dist/ShunTie.exe.sha256` 与 `dist/ShunTieSelfTest.exe.sha256`：

```
336ced81ffe42fcdcea57e1c7d8deebbb3eb9a9de6d00a7f187dc977fe3c6fb6  ShunTie.exe
ef5d1aeb06cdac6aa06502693e610388ea16712b074c8cace08d98e54e1b1c3a  ShunTieSelfTest.exe
```

## 自检

界面通过本机 `http://127.0.0.1` 加载，并用同一服务上的 `/api/list` 等 JSON 接口读取历史；若接口不可用，再回退到 WebView 消息。打开面板、界面加载完成或新复制入库时，程序也会主动把当前列表推到页面。

若怀疑复制没有被记入历史，或列表是空的，可在 Windows 上运行同目录下的 `ShunTieSelfTest.exe`（控制台程序，不要把它和主程序搞混）。它会：

1. 若能找到历史库副本（或设置环境变量 `SHUNTIE_SELFTEST_HISTORY`），用与正式应用相同的 `store.List` 校验条数，并启动本机 HTTP API，用 `GET /api/list` 核对相同条数（不会在日志里写出条目内容）；
2. 再向临时库写入测试条，并用同样的 `/api/list` 接口核对；
3. 保存当前剪贴板，写入一条唯一测试标记，通过与正式应用相同的监听和读取路径（含线程锁定、`AddClipboardFormatListener`、序列号轮询、Unicode 文本及 ANSI `CF_TEXT` 回退）等待抓到该标记，核对后恢复原剪贴板。

步骤和 PASS/FAIL 会打印在控制台，并写入 `%AppData%\ShunTie\selftest.log`（若该目录不可用，则写在 exe 同目录）。退出码 0 表示通过，非 0 表示失败。

也可以给 `ShunTie.exe` 加上 `--selftest` 参数。图形界面程序没有控制台，结果同样写入上述日志，并用对话框显示通过或失败。
