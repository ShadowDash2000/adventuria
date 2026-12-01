package energy_changed

type Source string

const (
	SourceDailyReward  Source = "daily_reward"
	SourceActivityDone Source = "activity_done"
	SourceActivityDrop Source = "activity_drop"
	SourceEnergyRefill Source = "energy_refill"
)
