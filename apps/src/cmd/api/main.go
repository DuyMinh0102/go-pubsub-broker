package main

type HealthOutput struct {
	Body struct {
		Status   string `json:"status" example:"ok"`
		Database string `json:"database" example:"connected"`
	}
}

type PublishInput struct {
	Topic string `path:"topic" minLength:"2" maxLength:"64" pattern:"^[a-zA-Z0-9._-]+$" doc:"Target topic name"`
	Body  struct {
		Event   string         `json:"event" minLength:"1" doc:"Event type (e.g. order.created)"`
		Payload map[string]any `json:"payload" doc:"Event JSON payload"`
	}
}

type PublishOutput struct {
	Body struct {
		Status string `json:"status" example:"ok"`
		Topic  string `json:"topic" example:"orders"`
		Event  string `json:"event" example:"order.created"`
	}
}

func main() {
}
