package gps

// GPS Type
const (
	GPS  = 1 // 卫星
	WIFI = 2 // WIFI
	LBS  = 3 // 基站
	FLS  = 4 // 多源融合定位 Multi-source Fusion Localization Service
	OTH  = 5 // 其他
)

// 根据GPS类型获取描述
func GetGpsTypeDesc(gpsType int) string {
	switch gpsType {
	case GPS:
		return "GPS"
	case WIFI:
		return "WIFI定位"
	case LBS:
		return "基站定位"
	case FLS:
		return "GPS+WIFI融合定位"
	default:
		return "UNKNOWN"
	}
}
