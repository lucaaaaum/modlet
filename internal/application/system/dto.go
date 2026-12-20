package system

// SystemSettingsDto groups the settings as the configuration file does, each
// with its value in force and whether the file or the environment locks it.
type SystemSettingsDto struct {
	Moderation ModerationSettingsDto `json:"moderation"`
	Retention  RetentionSettingsDto  `json:"retention" doc:"How many days reports are kept after they are registered, before they are deleted; 0 keeps them forever. Pending reports are never deleted"`
}

type ModerationSettingsDto struct {
	DefaultSystemPrompt  TextSettingDto `json:"default_system_prompt" doc:"Instructions the model gets before a report whose registration and profile give none"`
	PromptInjectionGuard BoolSettingDto `json:"prompt_injection_guard" doc:"Whether a report's payload reaches the model fenced off as data, when neither its registration nor its profile chooses"`
}

type RetentionSettingsDto struct {
	PositiveDays     IntSettingDto `json:"positive_days" doc:"Days reports whose latest review is positive are kept"`
	NegativeDays     IntSettingDto `json:"negative_days" doc:"Days reports whose latest review is negative are kept"`
	InconclusiveDays IntSettingDto `json:"inconclusive_days" doc:"Days reports whose latest review is inconclusive are kept"`
	UnreviewedDays   IntSettingDto `json:"unreviewed_days" doc:"Days failed and canceled reports, which have no review, are kept"`
}

type TextSettingDto struct {
	Value  string `json:"value"`
	Locked bool   `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

type BoolSettingDto struct {
	Value  bool `json:"value"`
	Locked bool `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

type IntSettingDto struct {
	Value  int  `json:"value"`
	Locked bool `json:"locked" doc:"Whether the configuration file or the environment sets this setting, so it cannot be changed through the API"`
}

func FromSettings(settings Settings, configured Configured) *SystemSettingsDto {
	locked := configured.Locked
	return &SystemSettingsDto{
		Moderation: ModerationSettingsDto{
			DefaultSystemPrompt:  TextSettingDto{Value: settings.DefaultSystemPrompt, Locked: locked[KeyDefaultSystemPrompt]},
			PromptInjectionGuard: BoolSettingDto{Value: settings.PromptInjectionGuard, Locked: locked[KeyPromptInjectionGuard]},
		},
		Retention: RetentionSettingsDto{
			PositiveDays:     IntSettingDto{Value: settings.Retention.Positive, Locked: locked[KeyRetentionPositiveDays]},
			NegativeDays:     IntSettingDto{Value: settings.Retention.Negative, Locked: locked[KeyRetentionNegativeDays]},
			InconclusiveDays: IntSettingDto{Value: settings.Retention.Inconclusive, Locked: locked[KeyRetentionInconclusiveDays]},
			UnreviewedDays:   IntSettingDto{Value: settings.Retention.Unreviewed, Locked: locked[KeyRetentionUnreviewedDays]},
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
	Retention *struct {
		PositiveDays     *int `json:"positive_days,omitempty" minimum:"0" maximum:"3650" doc:"Days reports whose latest review is positive are kept; 0 keeps them forever"`
		NegativeDays     *int `json:"negative_days,omitempty" minimum:"0" maximum:"3650" doc:"Days reports whose latest review is negative are kept; 0 keeps them forever"`
		InconclusiveDays *int `json:"inconclusive_days,omitempty" minimum:"0" maximum:"3650" doc:"Days reports whose latest review is inconclusive are kept; 0 keeps them forever"`
		UnreviewedDays   *int `json:"unreviewed_days,omitempty" minimum:"0" maximum:"3650" doc:"Days failed and canceled reports are kept; 0 keeps them forever"`
	} `json:"retention,omitempty"`
}

func (body SystemSettingsChangesDto) Changes() Changes {
	var changes Changes
	if body.Moderation != nil {
		changes.DefaultSystemPrompt = body.Moderation.DefaultSystemPrompt
		changes.PromptInjectionGuard = body.Moderation.PromptInjectionGuard
	}
	if body.Retention != nil {
		changes.Retention = RetentionChanges{
			Positive:     body.Retention.PositiveDays,
			Negative:     body.Retention.NegativeDays,
			Inconclusive: body.Retention.InconclusiveDays,
			Unreviewed:   body.Retention.UnreviewedDays,
		}
	}
	return changes
}
