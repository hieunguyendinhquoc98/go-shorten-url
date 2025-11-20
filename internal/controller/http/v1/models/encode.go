package models

type EncodeRequest struct {
	URL string `json:"url" binding:"required,url"`
}

func (r *EncodeRequest) GetURL() string {
	if r != nil {
		return r.URL
	}
	return ""
}

type EncodeResponse struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	ShortURL string `json:"short_url"`
}
