package model

// SignOzWebhook represents the complete SignOz webhook payload
type SigNozWebhook struct {
	Status            string            `json:"status"`
	CommonLabels      CommonLabels      `json:"commonLabels"`
	CommonAnnotations CommonAnnotations `json:"commonAnnotations"`
}

type CommonLabels struct {
	ThreadID string `json:"thread_id"`
	Service  string `json:"service"`
	Type     string `json:"type"`
}

type CommonAnnotations struct {
	Description string `json:"description"`
}
