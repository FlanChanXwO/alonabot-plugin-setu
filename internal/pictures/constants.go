package pictures

const (
	// catalogURL 固定目录过滤条件，不接受用户覆盖分级和原图主机。
	catalogURL       = "https://api.lolicon.app/setu/v2?size=original&r18=0&excludeAI=true&proxy=i.pximg.net"
	imageHost        = "i.pximg.net"
	downloadCapacity = 3
	// maxCatalogRounds 包含首次请求和最多两轮补取。
	maxCatalogRounds = 3
)
