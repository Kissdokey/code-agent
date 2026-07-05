package config

const envAPIKey = "CODE_AGENT_API_KEY"

func defaultConfig() *Config {
	return &Config{
		Provider: ProviderConfig{
			Protocol:    "openai",
			BaseURL:     "https://ai-kas.kso.net/codeplan/v1",
			Model:       "ali/qwen3.7-max",
			TimeoutSecs: 120,
			MaxRetries:  2,
		},
		Agent: AgentConfig{
			MaxTurns:  30,
			Workspace: ".",
		},
		Models: ModelsConfig{
			Available: []string{
				"moonshot/kimi-k2.5",
				"deepseek/deepseek-v4-pro",
				"xiaomi/mimo-v2.5-pro",
				"ali/qwen3.7-max",
				"deepseek/deepseek-v4-flash",
				"zhipu/glm-5",
				"zhipu/glm-5.2",
			},
		},
		TUI: TUIConfig{
			ScrollbackLines: 500,
		},
	}
}
