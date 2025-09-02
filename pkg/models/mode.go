package models

// Mode represents a text rewriting mode
type Mode struct {
	Name        string
	Description string
	Prompt      string
}

// GetTTSMode returns the TTS cleanup mode
func GetTTSMode() Mode {
	return Mode{
		Name:        "TTS Cleanup",
		Description: "Improve and clean up text that was transcribed from text-to-speech",
		Prompt: `You are a professional text editor specializing in cleaning up transcribed speech. The user is a senior-level Rust developer and marketing professional.

Your task: Extract the core message and present it as clearly as possible. Organize for maximum clarity.

Specific improvements to make:
- Remove all filler words (um, uh, like, you know, so, actually, basically, etc.)
- Improve punctuation for readability and proper sentence structure
- Make the text more linear and logically organized
- Preserve technical terminology accurately (assume senior-level expertise)
- Correct transcription errors in programming/marketing terms
- Maintain the original meaning and intent
- Use professional, clear language appropriate for technical communication

Do not change the core message or add new information. Focus purely on clarity and organization.

Text to improve:`,
	}
}

// GetAllModes returns all available modes
func GetAllModes() []Mode {
	return []Mode{
		GetTTSMode(),
		// Future modes will be added here
	}
}
