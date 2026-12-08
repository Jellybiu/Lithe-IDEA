Lithe #2766 / Draft #2802 · Windows x64 单文件历史验收

便携程序版本为 Lithe 0.8.29。
程序源码为 a89767edb4ab4795325029c2113759f269d90abd。
固定 Core 为 4f6ca86725aa05cf83c04a85d6f98e5047a1b428。

解压和打开

1. 解压 Actions 下载的 orca-pr2802-windows-x64-acceptance.zip。外层有
   README.txt、lithe-0.8.29-windows-amd64.zip 和 file-history-fixture.zip。
2. 将两个内层 ZIP 分别解压到自己的文件夹。程序使用便携包内的 lithe.exe。
   夹具 ZIP 解压后有一个 README.txt 和一个 file-history-fixture 文件夹。
   整个解压并保留 file-history-fixture 内的Git 元数据目录 .git。
3. 在 Windows 上确认同一用户可以运行 git --version。启动上述 lithe.exe，
   选择打开项目，定位到 file-history-fixture 根目录，其中有 config.go 和
   .git。若出现工作区信任对话框，确认路径是这个测试仓库后信任它。

验证 2 → 4 → 2

1. 在项目树中右键根目录的 config.go，选「Git → 显示历史」。
   Git 日志应预填路径 config.go，且从新到旧只显示两笔
   update config、create config。
2. 打开 Git 日志的「路径（Paths）」下拉，保持预填的 config.go 并点「应用」。
   日志应从新到旧显示四笔：update config、other directory、backup only、
   create config。再次打开下拉并点「清除」，路径应清空，四笔提交仍可见。
3. 在项目树打开根目录的 config.go。在编辑器正文上右键，再选
   「Git → 显示历史」。应回到同一个路径的两笔：update config、create config。

Git 仓库所有权

仅在 Git 报 dubious ownership 时处理。用启动 Lithe 的同一个 Windows 用户
打开 PowerShell。把下列示例路径替换为自己核对过的仓库绝对路径，再只信任
这个合成仓库。

    $repo = (Resolve-Path -LiteralPath 'C:\解压目录\file-history-fixture').Path
    git config --global --add safe.directory ($repo -replace '\\', '/')

回到 Lithe 刷新 Git 日志，再执行上述验证。
