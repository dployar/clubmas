package public

// Agentes de búsqueda y de consultas iniciadas por usuarios: permitidos.
var aiSearchAgents = []string{
	"OAI-SearchBot",
	"ChatGPT-User",
	"PerplexityBot",
	"Claude-SearchBot",
	"Claude-User",
}

// Rastreadores/tokens oficialmente destinados al entrenamiento: bloqueados.
var aiTrainingAgents = []string{
	"GPTBot",
	"ClaudeBot",
	"Google-Extended",
	"Applebot-Extended",
	"CCBot",
}
