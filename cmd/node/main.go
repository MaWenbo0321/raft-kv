// raft-kv 节点的启动入口。
//
// 负责：
//   - 解析命令行参数（节点 ID、集群成员地址列表、监听端口、数据目录等）
//   - 初始化 storage、raftnode、transport、api 各层并将其串联
//   - 启动 HTTP 服务，阻塞直到进程退出
//   - 监听 OS 信号（SIGINT/SIGTERM），触发优雅关闭

package main
import (
    "flag"
    "fmt"
    "strings"
)

func main() {
    id      := flag.Uint64("id", 0, "节点 ID(集群内唯一)")
    peers   := flag.String("peers", "", "集群成员列表，格式: id1=addr1,id2=addr2")
    port    := flag.Int("port", 8080, "HTTP 监听端口")
    dataDir := flag.String("data-dir", "./data", "WAL 和快照的存储目录")

    flag.Parse()

    // peers 字符串需要自行解析
    _ = parsePeers(*peers)
    fmt.Printf("id=%d port=%d dataDir=%s\n", *id, *port, *dataDir)
}

func parsePeers(raw string) map[uint64]string {
    result := map[uint64]string{}
    for seg := range strings.SplitSeq(raw, ",") {
        parts := strings.SplitN(seg, "=", 2)
        if len(parts) == 2 {
            var id uint64
            fmt.Sscanf(parts[0], "%d", &id)
            result[id] = parts[1]
        }
    }
    return result
}