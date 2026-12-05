
type RunRequest struct {
	PipelineID string `json:"pipeline_id" binding:"required"`
	Epochs     int    `json:"epochs" binding:"required,min=1,max=1000"`
	Executors  int    `json:"executors" binding:"required,min=1,max=50"`
}

func pipelineSubmitService(reqBody) {

}