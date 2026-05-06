// KV HTTP 接口的请求处理逻辑。
//
// 负责：
//   - 解析 HTTP 请求体，提取 key/value
//   - 对写操作（put/delete）调用 raftnode.Propose，等待日志提交后返回结果
//   - 对读操作（get）直接查询本地 FSM（线性读需先走 ReadIndex）
//   - 将非 Leader 的写请求重定向到 Leader 节点
//   - 统一错误响应格式（JSON）

package api
