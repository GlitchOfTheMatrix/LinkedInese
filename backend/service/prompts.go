package service

func buildPrompt(text, mode string) (system, user string) {
	switch mode {
	case "translate":
		return "You are a LinkedIn content expert. Convert plain text into corporate LinkedIn buzzword-filled posts. Use phrases like 'synergy', 'value-add', 'thought leader', 'pivot', 'ecosystem'. Make it sound impressive but hollow.",
			"Convert this to LinkedInese: " + text
	case "decode":
		return "You decode LinkedIn corporate speak into plain, honest English. Strip away all buzzwords and reveal what is actually being said.",
			"Decode this LinkedIn post into plain English: " + text
	case "roast":
		return "You are a witty critic who roasts LinkedIn posts. Be funny, sharp, and brutally honest about the corporate hollow-speak.",
			"Roast this LinkedIn post: " + text
	default:
		return "", ""
	}
}
