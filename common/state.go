package common

// 设备模式
const (
	audioModeOff        = iota // 关闭
	audioModeContinuous        // 持续
	audioModeVoice             // 声控
	audioModeManual            // 手动
)

// 设备真实状态
const (
	deviceStateNoActive         = 0  // 未激活
	deviceStateOnline           = 1  // 在线
	deviceStateRegister         = 2  // 注册
	deviceStateOffline          = 3  // 离线
	deviceStateOfflineHeartbeat = 4  // 待机
	deviceStateAuth             = 99 // 鉴权
)

// 设备心跳模式
const (
	// 在线模式
	heartbeatTypeOnline = 1
	// 待机模式
	heartbeatTypeStandby = 2
)

const (
	// 激活过期天数 365天
	ACTIVATION_EXPIRED_DAYS = 365
)

// 业务 设备状态 state 枚举
const (
	DEVICE_STATUS_ONLINE  = 1 // 在线 -> heartbeat
	DEVICE_STATUS_OFFLINE = 2 // 离线 -> offline
	DEVICE_STATUS_STANDBY = 3 // 待机 -> offline_heartbeat
)
