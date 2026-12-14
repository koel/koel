package config

import "go.laravel.com/config"

// configureQueue has jobs wait in the database for a worker unless QUEUE_CONNECTION says otherwise.
func configureQueue(queue *config.Queue, env *config.Env) {
	queue.Default = env.String("QUEUE_CONNECTION", "database")
}
