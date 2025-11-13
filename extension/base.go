package extension

import "github.com/PJNube/lib-nats/pjnnats"

type Extension struct {
	AppID  string `json:"appId"`
	Client *pjnnats.Client
}

func New(appId string) *Extension {
	return &Extension{
		AppID:  appId,
		Client: pjnnats.New(),
	}
}
