package config

var CatMap map[string]string

func GetCategories() map[string]string {

	if CatMap == nil {
		CatMap = make(map[string]string)
		if Category == nil {
			return nil
		}
		for k, v := range Category {
			for _, ext := range v {
				CatMap[ext] = k
			}
		}
	}

	return CatMap
}
