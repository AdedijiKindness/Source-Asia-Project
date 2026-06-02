package DB

type Product struct {
	Sku       string   `json:"sku"`
	Name      string   `json:"name"`
	ImageUrls []string `json:"image_urls"`
	VideoUrls []string `json:"video_urls"`
}

type Storage map[string]Product

var ProductStorage Storage = make(Storage)

func (p *Product) AppendImageUrl(s string) {
	p.ImageUrls = append(p.ImageUrls, s)
}

func (p *Product) AppendVidUrl(s string) {
	p.VideoUrls = append(p.VideoUrls, s)
}

func (p *Product) SetNameSku(n string, s string) {
	p.Name = n
	p.Sku = s
}
