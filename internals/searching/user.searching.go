package searching

import (
	"strings"
)

func SearchUserFromUsers(users []string, user string) (result []string) {

	result = []string{}
	strimmedUser := strings.ToLower(strings.TrimSpace(user))
	for _, usr := range users {
		if strings.Contains(strings.ToLower(strings.TrimSpace(usr)), strimmedUser) {
			result = append(result, usr)
		}
	}
	return

}
