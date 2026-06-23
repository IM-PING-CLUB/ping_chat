package service

type AblySyncInput struct {
	Channel string      `json:"channel"`
	Name    string      `json:"name"`
	Data    interface{} `json:"data"`
}
