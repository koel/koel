package config

import (
	"net"
	"strconv"

	"go.laravel.com/config"
)

const ServerSentEvents = "sse"

// BroadcastClient holds what the web client needs to listen for live events.
type BroadcastClient struct {
	Connection       string
	PusherAppKey     string
	PusherAppCluster string
	ReverbAppKey     string
	ReverbHost       string
	ReverbPort       int
	ReverbScheme     string
}

func BroadcastClientFromEnv(env *config.Env) BroadcastClient {
	return BroadcastClient{
		Connection:       env.String("BROADCAST_CONNECTION", ""),
		PusherAppKey:     env.String("PUSHER_APP_KEY", ""),
		PusherAppCluster: env.String("PUSHER_APP_CLUSTER", ""),
		ReverbAppKey:     env.String("REVERB_APP_KEY", ""),
		ReverbHost:       env.String("REVERB_HOST", ""),
		ReverbPort:       env.Int("REVERB_PORT", 443),
		ReverbScheme:     env.String("REVERB_SCHEME", "https"),
	}
}

func (client BroadcastClient) UsesReverb() bool {
	return client.Connection == "reverb"
}

func (client BroadcastClient) UsesServerSentEvents() bool {
	if client.Connection != "" {
		return client.Connection == ServerSentEvents
	}

	return client.PusherAppKey == ""
}

func configureBroadcasting(broadcasting *config.Broadcasting, env *config.Env) {
	pusherKey, hasPusherKey := env.Lookup("PUSHER_APP_KEY")

	switch connection, ok := env.Lookup("BROADCAST_CONNECTION"); {
	case ok && connection == ServerSentEvents:
		broadcasting.Connection = "discard"
	case ok:
		broadcasting.Connection = connection
	case hasPusherKey && pusherKey != "":
		broadcasting.Connection = "pusher"
	default:
		broadcasting.Connection = "discard"
	}

	if broadcasting.Connections == nil {
		broadcasting.Connections = map[string]config.BroadcastConnection{}
	}

	broadcasting.Connections["reverb"] = pusherCompatibleConnection(env, "REVERB", env.String("REVERB_HOST", "localhost"))

	if hasPusherKey {
		host := env.String("PUSHER_HOST", "api-"+env.String("PUSHER_APP_CLUSTER", "mt1")+".pusher.com")
		broadcasting.Connections["pusher"] = pusherCompatibleConnection(env, "PUSHER", host)
	}
}

func pusherCompatibleConnection(env *config.Env, prefix, host string) config.BroadcastConnection {
	port := env.Int(prefix+"_PORT", 443)
	scheme := env.String(prefix+"_SCHEME", "https")

	return config.BroadcastConnection{
		Driver: "reverb",
		AppID:  env.String(prefix+"_APP_ID", ""),
		Key:    env.String(prefix+"_APP_KEY", ""),
		Secret: env.String(prefix+"_APP_SECRET", ""),
		URL:    scheme + "://" + net.JoinHostPort(host, strconv.Itoa(port)),
	}
}
