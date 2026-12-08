package SearchPerson

import "strings"

func SearchPerson(users []string, keyword string) []string {
	hasil := []string{}

	for _, user := range users {
		if strings.Contains(strings.ToLower(user), strings.ToLower(keyword)) {
			hasil = append(hasil, user)
		}
	}

	return hasil
}