package greentea

import "strconv"

type Attr struct {
	Key   string
	Value string
	Next  *Attr
}

type Span struct {
	Service string
	Region  string
	UserID  string
	Attrs   *Attr
}

type Output struct {
	Key      string
	TagCount int
	Summary  []*Attr
}

func ProcessSpans(spans []Span) []Output {
	out := make([]Output, 0, len(spans))

	for _, s := range spans {
		var summary []*Attr

		// Keep only a few normalized attributes.
		for a := s.Attrs; a != nil; a = a.Next {
			n := &Attr{
				Key:   a.Key,
				Value: a.Value,
			}

			// Derive one extra object for some attrs.
			if len(a.Value) > 3 {
				n.Next = &Attr{
					Key:   a.Key + ".len",
					Value: strconv.Itoa(len(a.Value)),
				}
			}

			summary = append(summary, n)
		}

		out = append(out, Output{
			Key:      s.Service + ":" + s.Region + ":" + s.UserID,
			TagCount: len(summary),
			Summary:  summary,
		})
	}

	return out
}
