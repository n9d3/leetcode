package leetcode

func isIsomorphic(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sMap := map[byte]byte{}
	tMap := map[byte]byte{}

	for x := 0; x < len(s); x++ {
		sc, tc := s[x], t[x]
		if v, exist := sMap[s[x]]; exist && v != tc {
			return false
		}
		if v, exist := tMap[t[x]]; exist && v != sc {
			return false
		}
		sMap[sc] = tc
		tMap[tc] = sc
	}

	return true
}
