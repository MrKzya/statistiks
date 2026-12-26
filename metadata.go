package main

// Собираем дополнительные сведения о сообщении
func (s *MessageMetaStats) add(msg Message) {
	if msg.Edited != "" {
		s.Edited++
	}

	if msg.ForwardedFrom != "" {
		s.Forwarded++

		if s.Sources == nil {
			s.Sources = make(map[string]int)
		}

		s.Sources[msg.ForwardedFrom]++
	}

	if msg.ViaBot != "" {
		s.ViaBot++

		if s.Bots == nil {
			s.Bots = make(map[string]int)
		}

		s.Bots[msg.ViaBot]++
	}
}
