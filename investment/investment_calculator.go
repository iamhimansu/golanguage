package investment

import (
	"fmt"
	"math"
)

const inflationRate = 7.0

func Calculate() {
	var investmentAmount float64
	var years float64
	expectedReturnRate := 5.5

	outputText("Enter the investment amount: ")
	//fmt.Print("Enter the investment amount: ")
	fmt.Scan(&investmentAmount)

	outputText("Years: ")
	//fmt.Print("Years: ")
	fmt.Scan(&years)
	futureValue, futureRealValue := calculateInvestementValues(investmentAmount, expectedReturnRate, years)
	//futureValue := investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	//futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)

	fmt.Printf("Future value is: %.2f\n", futureValue)
	fmt.Printf("Future value (inflation adjusted): %.2f", futureRealValue)
}

func calculateInvestementValues(investmentAmount, expectedReturnRate, years float64) (fv, frv float64) {
	fv = investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	frv = fv / math.Pow(1+inflationRate/100, years)
	return
}

func outputText(text string) {
	fmt.Print(text)
}
