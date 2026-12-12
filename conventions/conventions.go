package conventions

import "sync"

type Entry struct {
	Key     string
	Values  []string
	Meaning string
}

type Kind struct {
	Name          string
	Group         string
	Version       string
	Resource      string
	SubjectValues []string
}

var (
	indexOnce       sync.Once
	labelIndex      map[string]int
	annotationIndex map[string]int
)

func indexes() (map[string]int, map[string]int) {
	indexOnce.Do(func() {
		labelIndex = index(Labels)
		annotationIndex = index(Annotations)
	})
	return labelIndex, annotationIndex
}

func index(entries []Entry) map[string]int {
	m := make(map[string]int, len(entries))
	for i, e := range entries {
		m[e.Key] = i
	}
	return m
}

func Label(key string) (Entry, bool) {
	labels, _ := indexes()
	i, ok := labels[key]
	if !ok {
		return Entry{}, false
	}
	return Labels[i], true
}

func Annotation(key string) (Entry, bool) {
	_, annotations := indexes()
	i, ok := annotations[key]
	if !ok {
		return Entry{}, false
	}
	return Annotations[i], true
}

func (e Entry) Allows(value string) bool {
	if len(e.Values) == 0 {
		return true
	}
	for _, v := range e.Values {
		if v == value {
			return true
		}
	}
	return false
}

func KindByName(name string) (Kind, bool) {
	for _, k := range Kinds {
		if k.Name == name {
			return k, true
		}
	}
	return Kind{}, false
}
