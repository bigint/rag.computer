package model

import (
	"encoding/json/jsontext"

	"github.com/bigint/rag.computer/server/settings"
)

type SettingsList struct {
	Specs  []settings.Spec           `json:"specs"`
	Values map[string]settings.Value `json:"values"`
}

type SettingsUpdate struct {
	Values map[string]jsontext.Value `json:"values"`
}

type SettingsReset struct {
	Keys []string `json:"keys"`
}

type SettingsTestResult struct {
	Status  string   `json:"status"`
	Checked []string `json:"checked"`
	Message string   `json:"message"`
}

func settingsDeclarations() []declaration {
	return []declaration{
		typeAs("SettingSpec", settings.Spec{}),
		typeAs("SettingValue", settings.Value{}),
		enumAs("SettingKind", settings.KindBool, settings.KindInt, settings.KindFloat, settings.KindString,
			settings.KindStringList, settings.KindIntList, settings.KindSelect, settings.KindSecret),
		enumAs("SettingGroup", settings.GroupSecurity, settings.GroupIngestion, settings.GroupQueue,
			settings.GroupSearch, settings.GroupChat, settings.GroupWebhooks, settings.GroupRetention),
		enumAs("SettingSource", settings.SourceDatabase, settings.SourceBootstrap, settings.SourceDefault),
		typeOf(SettingsList{}),
		typeOf(SettingsUpdate{}),
		typeOf(SettingsReset{}),
		typeOf(SettingsTestResult{}),
	}
}
