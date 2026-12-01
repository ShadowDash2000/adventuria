package events

type PartialEnergyRefillResultData struct {
	Price  int
	Amount int
}

type PartialEnergyRefillResult struct {
	data PartialEnergyRefillResultData
}

type PartialEnergyResultCreate struct {
	Price  int
	Amount int
}

func NewPartialEnergyRefillResult(data PartialEnergyResultCreate) *PartialEnergyRefillResult {
	return &PartialEnergyRefillResult{
		data: PartialEnergyRefillResultData{
			Price:  data.Price,
			Amount: data.Amount,
		},
	}
}

func (p *PartialEnergyRefillResult) Price() int {
	return p.data.Price
}

func (p *PartialEnergyRefillResult) SetPrice(n int) {
	p.data.Price = n
}

func (p *PartialEnergyRefillResult) Amount() int {
	return p.data.Amount
}

func (p *PartialEnergyRefillResult) SetAmount(n int) {
	p.data.Amount = n
}
