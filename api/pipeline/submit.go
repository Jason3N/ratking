
type KFPClient struct {
	BaseURL    string
	AuthToken  string
	HTTPClient string
}

type CreateRunRequest struct {
	DisplayName    string         `json:"display_name"`
	ExperimentID   string         `json:"experiment_id,omitempty"`
	PipelineVerRef PipelineVerRef `json:"pipeline_version_reference"`
	RuntimeConfig  RuntimeConfig  `json:"runtime_config,omitempty"`
}

type RunRequest struct {
	PipelineID string `json:"pipeline_id" binding:"required"`
	Epochs     int    `json:"epochs" binding:"required,min=1,max=1000"`
	Executors  int    `json:"executors" binding:"required,min=1,max=50"`
}

func (c *KFPClient, g *gin.Context) CreateRun(reqBody CreateRunRequest) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s/apis/v2beta1/runs", c.BaseURL)

	// Binding + Deserilization, ensure that the reqBody is correct
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Sprintf("Malformed JSON, please re-check submission reqBody")
	}

	// Validation and Sanitization
	req.Header.Set("Content-Type", "application/json")

	// Business Logic
	run, err := pipelineService.Submit(
        c.Request.Context(), req,
    )

	if err != nil {
		return 
	}

	// External Operations, submit the run to KFP

	// Response from Gin
	g.JSON(200, gin.H{
		"runID": run.ID
		"status": "submitted"
	})

}