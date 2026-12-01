package translations

// The translation services that can be chosen with a key: DeepL, a translator, and hosted AI models.
const (
	ServiceDeepL      = "deepl"
	ServiceOpenAI     = "openai"
	ServiceAnthropic  = "anthropic"
	ServiceGemini     = "gemini"
	ServiceGroq       = "groq"
	ServiceOpenRouter = "openrouter"
	ServicePLaMo      = "plamo"
)

// ServiceInfo is a translation service that can be chosen in Settings: its name, where to make a key for it, and whether
// one of its models is chosen. A translator such as DeepL has no models to choose.
type ServiceInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	KeyURL string `json:"keyUrl"`
	Models bool   `json:"models"`
	// chatURL is the address of its OpenAI-style chat API, up to /v1; empty for one with an API of its own.
	chatURL string
}

// Services lists the translation services, in the order Settings shows them.
func Services() []ServiceInfo {
	return []ServiceInfo{
		{ID: ServiceDeepL, Name: "DeepL", KeyURL: "https://www.deepl.com/your-account/keys"},
		{ID: ServiceOpenAI, Name: "OpenAI", KeyURL: "https://platform.openai.com/api-keys", Models: true,
			chatURL: "https://api.openai.com/v1"},
		{ID: ServiceAnthropic, Name: "Anthropic Claude", KeyURL: "https://platform.claude.com/settings/keys",
			Models: true},
		{ID: ServiceGemini, Name: "Google Gemini", KeyURL: "https://aistudio.google.com/apikey", Models: true,
			chatURL: "https://generativelanguage.googleapis.com/v1beta/openai"},
		{ID: ServiceGroq, Name: "Groq", KeyURL: "https://console.groq.com/keys", Models: true,
			chatURL: "https://api.groq.com/openai/v1"},
		{ID: ServiceOpenRouter, Name: "OpenRouter", KeyURL: "https://openrouter.ai/settings/keys", Models: true,
			chatURL: "https://openrouter.ai/api/v1"},
		{ID: ServicePLaMo, Name: "PLaMo", KeyURL: "https://plamo.preferredai.jp/api", Models: true,
			chatURL: "https://api.platform.preferredai.jp/v1"},
	}
}

func serviceByID(id string) (ServiceInfo, bool) {
	for _, s := range Services() {
		if s.ID == id {
			return s, true
		}
	}
	return ServiceInfo{}, false
}
