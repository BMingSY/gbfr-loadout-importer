# GBFR Loadout Importer

独立的 Windows 桌面工具，只处理 Granblue Fantasy: Relink 的配装导入。

## 功能流程

1. 粘贴 `relink.cleista.cc` 的配装链接
2. 在线配装转换为 `gbfr-loadout` JSON
3. 复制或下载 JSON
4. 选择本地 `SaveData*.dat`，预览后写入配装槽

专精会一起同步。网站返回的 50 点可选专精节点会转换为存档 3007 节点哈希，根节点和 100 点专精卡由游戏自动计算，不会重复写入。

链接转 JSON 不依赖本地存档。直接写入时，目标角色必须在该存档里至少保存过一套配装。游戏的角色块位置会随转换存档和 DLC 存档变化，工具不会按角色序号猜位置。先在游戏中给该角色保存任意一套配装，再重新解析链接即可。

写入前请完全退出游戏。工具默认建议先写入副本，确认游戏正常后再覆盖原存档。

## 构建

需要 Go 1.23、Node.js 和 Wails 2。

```powershell
npm --prefix frontend install
wails build -platform windows/amd64
```

不要用普通的 `go build` 代替 Wails 构建，桌面资源需要由 `wails build` 嵌入。

仓库只包含链接解析、JSON 导出和存档导入所需代码，没有其他游戏补丁、进程修改、在线分享或收款页面。
