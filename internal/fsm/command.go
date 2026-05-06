// Raft 日志条目中携带的业务命令的编解码。
//
// 负责：
//   - 定义 Command 结构体（OpType、Key、Value、ReqID）
//   - 提供 Encode(cmd) → []byte 和 Decode([]byte) → cmd 两个函数
//   - ReqID 用于在 propose.go 中匹配 Proposal 与其响应 channel

package fsm
