package system

// SystemSettingsDto groups the settings as the configuration file does, each
// with its value in force and whether the file or the environment locks it.
type SystemSettingsDto struct {
	Moderation ModerationSettingsDto `json:"moderation"`
}

type ModerationSettingsDto struct {
	DefaultSystemPrompt  TextSettingDto `json:"default_system_prompt" doc:"Instructions the model gets before a report whose registration and profile give none"`
	PromptInjectionGuard BoolSettingDto `json:"prompt_injection_guard" doc:"Whether a report's payload reaches the model fenced off as data, when neither its registration nor its profile chooses"`
}

type TextSettingDto struct {
	Value  string `json:"value"`
	Locked bool   `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

type BoolSettingDto struct {
	Value  bool `json:"value"`
	Locked bool `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

func FromSettings(settings Settings, configured Configured) *SystemSettingsDto {
	locked := configured.Locked
	return &SystemSettingsDto{
		Moderation: ModerationSettingsDto{
			DefaultSystemPrompt:  TextSettingDto{Value: settings.DefaultSystemPrompt, Locked: locked[KeyDefaultSystemPrompt]},
			PromptInjectionGuard: BoolSettingDto{Value: settings.PromptInjectionGuard, Locked: locked[KeyPromptInjectionGuard]},
		},
	}
}

// SystemSettingsChangesDto is what a client sends to change settings, grouped
// as the configuration file does; settings left out stay as they are.
type SystemSettingsChangesDto struct {
	Moderation *struct {
		DefaultSystemPrompt  *string `json:"default_system_prompt,omitempty" minLength:"1" maxLength:"20000" doc:"Instructions the model gets before a report whose registration and profile give none"`
		PromptInjectionGuard *bool   `json:"prompt_injection_guard,omitempty" doc:"Whether a report's payload reaches the model fenced off as data, when neither its registration nor its profile chooses"`
	} `json:"moderation,omitempty"`
}

func (body SystemSettingsChangesDto) Changes() Changes {
	if body.Moderation == nil {
		return Changes{}
	}
	return Changes{
		DefaultSystemPrompt:  body.Moderation.DefaultSystemPrompt,
		PromptInjectionGuard: body.Moderation.PromptInjectionGuard,
	}
}
