package gps

// 设备模式
const (
	D_audioModeOff        = iota // 关闭
	D_audioModeContinuous        // 持续
	D_audioModeVoice             // 声控
	D_audioModeManual            // 手动
)

// 设备真实状态
const (
	D_deviceStateNoActive         = 0  // 未激活
	D_deviceStateOnline           = 1  // 在线
	D_deviceStateRegister         = 2  // 注册
	D_deviceStateOffline          = 3  // 离线
	D_deviceStateOfflineHeartbeat = 4  // 待机
	D_deviceStateAuth             = 99 // 鉴权
)

// 设备心跳模式
const (
	// 在线模式
	D_heartbeatTypeOnline = 1
	// 待机模式
	D_heartbeatTypeStandby = 2
)

const (
	// 激活过期天数 365天
	D_ACTIVATION_EXPIRED_DAYS = 365
)

// 业务 设备状态 state 枚举
const (
	D_DEVICE_STATUS_ONLINE  = 1 // 在线 -> heartbeat
	D_DEVICE_STATUS_OFFLINE = 2 // 离线 -> offline
	D_DEVICE_STATUS_STANDBY = 3 // 待机 -> offline_heartbeat
)

// GetDeviceStateDesc 获取设备状态描述
func GetDeviceStateDesc(state int) string {
	switch state {
	case D_deviceStateOnline:
		return "在线"
	case D_deviceStateOffline:
		return "离线"
	case D_deviceStateOfflineHeartbeat:
		return "待机"
	case D_deviceStateRegister:
		return "注册"
	case D_deviceStateAuth:
		return "鉴权"
	default:
		return "未知"
	}
}
