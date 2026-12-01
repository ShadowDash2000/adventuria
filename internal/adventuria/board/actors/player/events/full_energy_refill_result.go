package events

type FullEnergyRefillResultData struct {
	Price int
}

type FullEnergyRefillResult struct {
	data FullEnergyRefillResultData
}

func NewFullEnergyRefillResult(price int) *FullEnergyRefillResult {
	return &FullEnergyRefillResult{
		data: FullEnergyRefillResultData{
			Price: price,
		},
	}
}

func (f *FullEnergyRefillResult) Price() int {
	return f.data.Price
}

func (f *FullEnergyRefillResult) SetPrice(n int) {
	f.data.Price = n
}
