# IPTV CN
每天定时从 <https://github.com/iptv-org/iptv> 过滤得到中文相关的直播台，只包含 `720p/1080p/2160p` 清晰度的。

本项目通过 `VS Code + Roo Code` 生成，模型为 `gemini-2.5-flash` ，提示词为：

```markdown
实现一个m3u文件解析程序，要求：

1. 使用golang作为编程语言，项目名为 `iptv-cn-filter`
2. m3u文件从 <https://iptv-org.github.io/iptv/index.m3u> 下载得到，链接地址支持通过命令行参数传入
3. 读取文件内容，过滤掉不包含中文的行。注意中文往往在 `#EXTINF` 开头的行中，其下一行才是真实的 `m3u` 链接，也需要保留
4. 对上述的结果进行二次过滤，仅保留包含'720p', '1080p', '2160p'的行，与上述要求3一样，其下一行也需要保留
5. 将最终结果通过 `webdav` 协议同步到指定的服务上，`webdav` 支持通过 `json` 文件配置，支持通过命令行参数传入
```
