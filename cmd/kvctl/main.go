// kvctl 命令行客户端的入口。
//
// 负责：
//   - 解析子命令（get / put / delete / members 等）及其参数
//   - 通过 HTTP 向集群 Leader 发送请求并打印响应
//   - 提供人类友好的输出格式（纯文本 / JSON）

package main
