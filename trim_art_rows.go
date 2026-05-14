
package main

import "strings"

func TrimArtRows(rows []string) []string {
	res := make([]string, len(rows))
	for i, v := range rows {
		if strings.Trim(v, " ") == " " {
			res[i] = v
			continue
		}
	res[i] = strings.TrimRight(v, " ")
		}
	return res
}