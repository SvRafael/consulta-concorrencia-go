package fetcher

import (
	"buscador/internal/models"
	"math/rand"
	"sync"
	"time"
)

func FetchPrices(priceChannel chan<- models.PriceDetails) {
	var wg sync.WaitGroup
	wg.Add(4)

	go func() {
		defer wg.Done()
		priceChannel <- FetchPriceFromSite1()
	}()

	go func() {
		defer wg.Done()
		priceChannel <- FetchPriceFromSite2()
	}()

	go func() {
		defer wg.Done()
		priceChannel <- FetchPriceFromSite3()
	}()

	go func() {
		defer wg.Done()
		FetchAndSendMultiplePrices(priceChannel)
	}()

	wg.Wait()
	close(priceChannel)
}

// Buscar preços de diferentes sites
func FetchPriceFromSite1() models.PriceDetails {
	time.Sleep(1 * time.Second)
	return models.PriceDetails{
		StoreName: "Lojas Americanas",
		Value:     rand.Float64() * 100,
		Timestamp: time.Now(),
	}
}

func FetchPriceFromSite2() models.PriceDetails {
	time.Sleep(3 * time.Second)
	return models.PriceDetails{
		StoreName: "Magalu",
		Value:     rand.Float64() * 100,
		Timestamp: time.Now(),
	}
}

func FetchPriceFromSite3() models.PriceDetails {
	time.Sleep(2 * time.Second)
	return models.PriceDetails{
		StoreName: "Kabum",
		Value:     rand.Float64() * 100,
		Timestamp: time.Now(),
	}
}

func FetchAndSendMultiplePrices(priceChannel chan<- models.PriceDetails) {
	time.Sleep(6 * time.Second)
	prices := []models.PriceDetails{
		{
			StoreName: "Pichau",
			Value:     rand.Float64() * 100,
			Timestamp: time.Now(),
		},
		{
			StoreName: "Terabyte",
			Value:     rand.Float64() * 100,
			Timestamp: time.Now(),
		},
		{
			StoreName: "Casas Bahia",
			Value:     rand.Float64() * 100,
			Timestamp: time.Now(),
		},
	}

	for _, price := range prices {
		priceChannel <- price
	}
}
