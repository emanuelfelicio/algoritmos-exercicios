package algoritmosexercicios

func minWindow(s string, t string) string {
	targetMap := make(map[byte]int, len(t))
	windowMap := make(map[byte]int, len(t))

	for i := 0; i < len(t); i++ {
		targetMap[t[i]]++
	}

	// need e have são usados para a condição de parada, sem precisar iterar no map a cada adição no windowMap
	need := len(targetMap)
	have := 0
	// ponteiros da janela
	l, r := 0, 0

	res := ""

	for r < len(s) {
		windowMap[s[r]]++

		// se 'concluimos' uma entrada do map então have++
		if windowMap[s[r]] == targetMap[s[r]] && targetMap[s[r]] > 0 {
			have++
		}

		// escolhe menor resposta e encolhe a janela movendo à esquerda
		for have == need {

			if len(res) > len(s[l:r+1]) || res == "" {
				res = s[l : r+1]
			}

			windowMap[s[l]]--

			if windowMap[s[l]] < targetMap[s[l]] && targetMap[s[r]] > 0 {
				have--
			}

			l++
		}

		r++
	}

	return res
}
