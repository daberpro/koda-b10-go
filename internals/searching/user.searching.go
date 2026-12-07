package searching

import (
	"strings"
)

func SearchUserFromUsers(users []string, keyword string) (result []string) {

	result = make([]string, 0, cap(users))
	trimmedKeyword := strings.ToLower(strings.TrimSpace(keyword))
	for _, usr := range users {
		if strings.Contains(strings.ToLower(strings.TrimSpace(usr)), trimmedKeyword) {
			result = append(result, usr)
		}
	}
	return

}
