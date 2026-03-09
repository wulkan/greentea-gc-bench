package greentea

import (
	"strings"
)

type Record struct {
	Service string
	Region  string
	User    string
	Action  string
	Tags    []string
}

func ProcessLines(lines []string) []Record {
	out := make([]Record, 0, len(lines))

	for _, line := range lines {
		fields := strings.Fields(line)

		values := make(map[string]string, len(fields))
		for _, f := range fields {
			parts := strings.SplitN(f, "=", 2)
			if len(parts) != 2 {
				continue
			}
			values[parts[0]] = parts[1]
		}

		tags := make([]string, 0, len(values))
		for k, v := range values {
			tags = append(tags, k+":"+strings.ToLower(v))
		}

		out = append(out, Record{
			Service: values["service"],
			Region:  values["region"],
			User:    values["user"],
			Action:  values["action"],
			Tags:    tags,
		})
	}

	return out
}
