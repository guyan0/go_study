package main

type Code int

func (c Code) GetMsg() string {
	switch c {
	case SuccessCode:
		return "Success"
	case ServiceErrorCode:
		return "Service Error"
	case NetworkError:
		return "Network Error"
	default:
		return "Unknown Error"
	}
}

func (c Code) OK() (code Code, msg string) {
	return c, c.GetMsg()
}

const (
	SuccessCode      Code = 0
	ServiceErrorCode Code = 1001
	NetworkError     Code = 1002
)

//func getCodeMsg(code Code) (msg string) {
//	switch code {
//	case SuccessCode:
//		return "Success"
//	case ServiceErrorCode:
//		return "Service Error"
//	case NetworkError:
//		return "Network Error"
//	default:
//		return "Unknown Error"
//	}
//}

func webServer(name string) (code Code, msg string) {
	if name == "1" {
		return ServiceErrorCode.OK()
	}
	if name == "2" {
		return NetworkError.OK()
	}
	return SuccessCode.OK()
}
func main() {

}
