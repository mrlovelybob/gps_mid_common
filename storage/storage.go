package storage

// 存储类型
const (
	StorageDriverMySQL      = "mysql"
	StorageDriverRedis      = "redis"
	StorageDriverClickHouse = "clickhouse"
	StorageDriverBoth       = "both" // mysql与clickhouse双写
	StorageDriverLocal      = "local"
	StorageDriverNone       = "none"
)
