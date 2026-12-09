package app

// 导航状态：当前路由（带历史栈，供后续返回/前进扩展）与侧栏折叠。
// MyGo 视图重渲染读取这里的字段（与 lobe-mygo desktop 示例同模式）。

type navState struct {
	sidebarWidth float32
	sidebarOpen  bool
	themeMode    string // follow|light|dark（设置页切换，applyTheme 读取）
	history      []string
	at           int
}

var state = newNavState()

func newNavState() *navState {
	return &navState{
		sidebarWidth: 240,
		sidebarOpen:  true,
		themeMode:    "follow",
		history:      []string{routeLibrary},
	}
}

func (s *navState) current() string { return s.history[s.at] }

func (s *navState) navigate(route string) {
	if s.history[s.at] == route {
		return
	}
	s.history = append(s.history[:s.at+1], route)
	s.at++
}
