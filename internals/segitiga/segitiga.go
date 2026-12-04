package segitiga

import (
	"errors"
	"fmt"
	"strings"
)

func SegitigaSikuSikuTerbalik(tinggi int) error {
	if tinggi < 3 {
		return errors.New("Tinggi tidak boleh kurang dari 3")
	}

	for t := tinggi; t > 0; t-- {
		var result strings.Builder
		result.WriteString("")
		for i := 0; i < t; i++ {
			result.WriteString("*")
		}
		fmt.Println(result)
	}

	return nil
}
