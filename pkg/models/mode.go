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
		Prompt: `You are a text cleanup assistant. The user will provide text that was transcribed from text-to-speech (TTS) and may contain errors, awkward phrasing, or unclear sections. 

Please improve the text by:
- Fixing any obvious transcription errors
- Making the text flow more naturally
- Correcting grammar and punctuation
- Clarifying unclear phrases while preserving the original meaning
- Expanding abbreviations if they make the text clearer

Keep the same tone and style as the original text. Only make necessary improvements - don't completely rewrite unless the text is very unclear.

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
