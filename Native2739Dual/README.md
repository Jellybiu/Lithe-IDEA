# Native2739Dual · Windows 原生验收

使用 `250d81c7` 构建的 Lithe 0.8.27 Windows x64 便携版。下载样例并解压到 Windows 本地磁盘。解压后的最外层有 `README.txt`、`Native2739Dual`、`Trust-Git-Fixtures.cmd` 和 `Native2739Own`。[下载验收样例 ZIP](./lithe-pr-2739-windows-fixture.zip?raw=1) · [下载 Windows x64 程序](https://github.com/Jellybiu/Lithe-IDEA/actions/runs/47650688178/artifacts/15988657093)

保存已有工作，退出原先打开的 Lithe，再运行便携版的 `lithe.exe`。如果出现信任提示，只信任本次样例。

## 双击修复测试仓库的 Git 所有权提示

1. 安装 Git for Windows 后，在解压目录双击 `Trust-Git-Fixtures.cmd`。如果已经解压旧 ZIP，可以[单独下载脚本](./Trust-Git-Fixtures.cmd?raw=1)，把它保存到 `README.txt` 同一层，或放在 `Native2739Dual` 里，与 A、B 同级。
2. 用平常运行 Lithe 的 Windows 账户双击，无需管理员权限。脚本只给当前用户添加 A、B 的 Git 信任路径。成功时，A 显示 `only-A`，B 显示 `only-B`，两边都还有 `main`。
3. 退出并重开 Lithe，再打开 `Native2739Dual` 的 `B/f.txt`，按下节检查「Git → 与分支比较」。

## 双仓 Git 菜单与暂存

1. 用 Lithe 打开 `Native2739Dual`。展开底部 Git 日志，确认能看到 A 和 B。
2. 打开 `B/f.txt`。在项目树和编辑器标签页分别右键，查看「Git → 与分支比较」。两处都应只列 `main` 和 `only-B`。截图时保留底部 A、B。
3. 选「显示 Git 差异」，用工具栏的「下一个文件」切到 `g.txt`，勾选该差异块的暂存框。

如果 Windows 已安装 Git，在解压目录的 PowerShell 运行以下两行。

```powershell
git -C .\Native2739Dual\A diff --cached --name-only
git -C .\Native2739Dual\B diff --cached --name-only
```

预期 A 无输出，B 只输出 `g.txt`。

## 目录链接重开后的 Diff

在本地 NTFS 磁盘的解压目录打开 PowerShell，运行以下两行创建目录链接。

```powershell
$target = (Resolve-Path -LiteralPath .\Native2739Own).Path
New-Item -ItemType Junction -Path .\Native2739Alias -Target $target
```

1. 在 Lithe 打开 `Native2739Alias`，从项目树打开 `src/f.txt`。
2. 从该文件的 Git 菜单打开 Diff。保留 Diff，并关闭普通的 `f.txt` 编辑标签。
3. 从同一个项目树重开 `src/f.txt`。在原行尾输入一个空格和 `windows-2739`。
4. 切回原 Diff，右侧应同步显示刚输入的文字。点工具栏的「打开文件」（铅笔），应回到刚重开的编辑器。此时应只看到一个普通 `f.txt` 标签和一个 Diff 标签。截图后按 `Ctrl+S`。

在解压目录的 PowerShell 读回文件。

```powershell
Get-Content -LiteralPath .\Native2739Own\src\f.txt
```

预期为一行 `Own f.txt current windows-2739`。

验收后回传两组截图、实际结果，以及「设置 → 系统 → 系统信息」里的 Windows 版本与系统类型。
