package genres

import "adventuria/internal/adventuria/genres/service/view"

type genreView struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

func genreToView(genre *genresview.Genre) *genreView {
	return &genreView{
		Id:   genre.Id,
		Name: genre.Name,
	}
}

func genresToView(genres []*genresview.Genre) []*genreView {
	res := make([]*genreView, len(genres))
	for i, genre := range genres {
		res[i] = genreToView(genre)
	}
	return res
}
