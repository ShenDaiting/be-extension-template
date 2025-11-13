package constants

import "time"

// Ros Server will request this extension using this ID in app-proxy
const ExtensionID = "myextension"

var (
	NatsConnectionUUID   = "local"
	NatsResponderTimeout = time.Second * 10
)

const (
	Profile = "BE"
	Vendor  = "PJNube"
)
