package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

type WeatherInput struct {
	Location string `json:"location" jsonschema:"description=City name or location to query weather for, e.g. Beijing, London, Tokyo"`
}

type WeatherOutput struct {
	Success     bool   `json:"success"`
	Location    string `json:"location"`
	Temperature string `json:"temperature"`
	Condition   string `json:"condition"`
	Humidity    string `json:"humidity"`
	Wind        string `json:"wind"`
	FeelsLike   string `json:"feels_like"`
	Error       string `json:"error,omitempty"`
}

func NewWeatherTool() tool.InvokableTool {
	t, err := utils.InferOptionableTool(
		"weather_query",
		"Query current weather conditions for any city worldwide. Returns temperature, humidity, wind speed, and weather conditions. Use this tool when the user asks about weather, temperature, or climate at a specific location.",
		func(ctx context.Context, input *WeatherInput, opts ...tool.Option) (output string, err error) {
			log.Printf("Querying weather for: %s", input.Location)

			client := &http.Client{Timeout: 10 * time.Second}
			url := fmt.Sprintf("https://wttr.in/%s?format=j1", input.Location)

			resp, err := client.Get(url)
			if err != nil {
				return "", fmt.Errorf("failed to query weather: %w", err)
			}
			defer resp.Body.Close()

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return "", fmt.Errorf("failed to read weather response: %w", err)
			}

			var wttrData struct {
				CurrentCondition []struct {
					TempC      string `json:"temp_C"`
					FeelsLikeC string `json:"FeelsLikeC"`
					Humidity   string `json:"humidity"`
					WeatherDesc []struct {
						Value string `json:"value"`
					} `json:"weatherDesc"`
					WindspeedKmph string `json:"windspeedKmph"`
				} `json:"current_condition"`
				NearestArea []struct {
					AreaName []struct {
						Value string `json:"value"`
					} `json:"areaName"`
				} `json:"nearest_area"`
			}

			if err := json.Unmarshal(body, &wttrData); err != nil {
				return "", fmt.Errorf("failed to parse weather data: %w", err)
			}

			if len(wttrData.CurrentCondition) == 0 {
				out := WeatherOutput{Success: false, Error: "no weather data available"}
				b, _ := json.Marshal(out)
				return string(b), nil
			}

			cc := wttrData.CurrentCondition[0]
			location := input.Location
			if len(wttrData.NearestArea) > 0 && len(wttrData.NearestArea[0].AreaName) > 0 {
				location = wttrData.NearestArea[0].AreaName[0].Value
			}

			condition := ""
			if len(cc.WeatherDesc) > 0 {
				condition = cc.WeatherDesc[0].Value
			}

			out := WeatherOutput{
				Success:     true,
				Location:    location,
				Temperature: cc.TempC + "°C",
				Condition:   condition,
				Humidity:    cc.Humidity + "%",
				Wind:        cc.WindspeedKmph + " km/h",
				FeelsLike:   cc.FeelsLikeC + "°C",
			}

			b, _ := json.Marshal(out)
			log.Printf("Weather result for %s: %s°C, %s", location, cc.TempC, condition)
			return string(b), nil
		})
	if err != nil {
		log.Fatal(err)
	}
	return t
}
