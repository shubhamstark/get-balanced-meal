package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Unit string

type Nutrition struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
	Unit   Unit    `json:"unit"`
}

type BaseFood struct {
	ID                int
	Name              string
	CaloriesPer100g   float64
	ProteinPer100g    float64
	CarbsPer100g      float64
	FatPer100g        float64
	NutritionsPer100g []Nutrition
	Category          string // "protein", "starch", "fruit", "veg"
}

type MealItem struct {
	Name       string      `json:"name"`
	Portion    float64     `json:"portion_grams"`
	Nutritions []Nutrition `json:"nutritions"`
}

type MealResponse struct {
	Meal  []MealItem  `json:"meal"`
	Total []Nutrition `json:"total_nutritions"`
}

var foods = []BaseFood{
	{1, "Chicken Breast Cooked", 165, 31, 0, 3.6, []Nutrition{
		{"Calories", 165, "kcal"},
		{"Protein", 31, "g"},
		{"Carbohydrate", 0, "g"},
		{"Fat", 3.6, "g"},
	}, "protein"},
	{2, "Prawns Boiled", 99, 24, 0.2, 0.3, []Nutrition{
		{"Calories", 99, "kcal"},
		{"Protein", 24, "g"},
		{"Carbohydrate", 0.2, "g"},
		{"Fat", 0.3, "g"},
	}, "protein"},
	{3, "Tilapia Fish Cooked", 128, 26, 0, 2.7, []Nutrition{
		{"Calories", 128, "kcal"},
		{"Protein", 26, "g"},
		{"Carbohydrate", 0, "g"},
		{"Fat", 2.7, "g"},
	}, "protein"},
	{4, "Lamb Lean Cooked", 176, 28, 0, 6, []Nutrition{
		{"Calories", 176, "kcal"},
		{"Protein", 28, "g"},
		{"Carbohydrate", 0, "g"},
		{"Fat", 6, "g"},
	}, "protein"},
	{5, "Boiled Egg", 155, 13, 1, 11, []Nutrition{
		{"Calories", 155, "kcal"},
		{"Protein", 13, "g"},
		{"Carbohydrate", 1, "g"},
		{"Fat", 11, "g"},
	}, "protein"},
	{6, "Plain Curd Yogurt", 60, 5, 7, 1, []Nutrition{
		{"Calories", 60, "kcal"},
		{"Protein", 5, "g"},
		{"Carbohydrate", 7, "g"},
		{"Fat", 1, "g"},
	}, "protein"},
	{7, "Low Fat Buttermilk", 40, 3.3, 5, 1, []Nutrition{
		{"Calories", 40, "kcal"},
		{"Protein", 3.3, "g"},
		{"Carbohydrate", 5, "g"},
		{"Fat", 1, "g"},
	}, "protein"},
	{8, "Almonds Raw", 579, 21, 22, 50, []Nutrition{
		{"Calories", 579, "kcal"},
		{"Protein", 21, "g"},
		{"Carbohydrate", 22, "g"},
		{"Fat", 50, "g"},
	}, "protein"},
	{9, "Digestive Biscuits", 480, 7, 64, 21, []Nutrition{
		{"Calories", 480, "kcal"},
		{"Protein", 7, "g"},
		{"Carbohydrate", 64, "g"},
		{"Fat", 21, "g"},
	}, "starch"},
	{10, "Boiled Corn", 96, 3.4, 21, 1.5, []Nutrition{
		{"Calories", 96, "kcal"},
		{"Protein", 3.4, "g"},
		{"Carbohydrate", 21, "g"},
		{"Fat", 1.5, "g"},
	}, "starch"},
	{11, "Boiled Potato", 86, 1.7, 20, 0.1, []Nutrition{
		{"Calories", 86, "kcal"},
		{"Protein", 1.7, "g"},
		{"Carbohydrate", 20, "g"},
		{"Fat", 0.1, "g"},
	}, "starch"},
	{12, "Apple Raw", 52, 0.3, 14, 0.2, []Nutrition{
		{"Calories", 52, "kcal"},
		{"Protein", 0.3, "g"},
		{"Carbohydrate", 14, "g"},
		{"Fat", 0.2, "g"},
	}, "fruit"},
	{13, "Orange Raw", 47, 0.9, 12, 0.1, []Nutrition{
		{"Calories", 47, "kcal"},
		{"Protein", 0.9, "g"},
		{"Carbohydrate", 12, "g"},
		{"Fat", 0.1, "g"},
	}, "fruit"},
	{14, "Papaya Raw", 43, 0.5, 11, 0.3, []Nutrition{
		{"Calories", 43, "kcal"},
		{"Protein", 0.5, "g"},
		{"Carbohydrate", 11, "g"},
		{"Fat", 0.3, "g"},
	}, "fruit"},
	{15, "Grapes Raw", 69, 0.7, 18, 0.2, []Nutrition{
		{"Calories", 69, "kcal"},
		{"Protein", 0.7, "g"},
		{"Carbohydrate", 18, "g"},
		{"Fat", 0.2, "g"},
	}, "fruit"},
	{16, "Kiwi Raw", 61, 1.1, 15, 0.5, []Nutrition{
		{"Calories", 61, "kcal"},
		{"Protein", 1.1, "g"},
		{"Carbohydrate", 15, "g"},
		{"Fat", 0.5, "g"},
	}, "fruit"},
	{17, "Broccoli Steamed", 35, 2.4, 7, 0.4, []Nutrition{
		{"Calories", 35, "kcal"},
		{"Protein", 2.4, "g"},
		{"Carbohydrate", 7, "g"},
		{"Fat", 0.4, "g"},
	}, "veg"},
	{18, "Cauliflower Cooked", 23, 1.8, 4, 0.5, []Nutrition{
		{"Calories", 23, "kcal"},
		{"Protein", 1.8, "g"},
		{"Carbohydrate", 4, "g"},
		{"Fat", 0.5, "g"},
	}, "veg"},
	{19, "Carrot Raw", 41, 0.9, 10, 0.2, []Nutrition{
		{"Calories", 41, "kcal"},
		{"Protein", 0.9, "g"},
		{"Carbohydrate", 10, "g"},
		{"Fat", 0.2, "g"},
	}, "veg"},
	{20, "Eggplant Cooked", 33, 0.8, 8, 0.2, []Nutrition{
		{"Calories", 33, "kcal"},
		{"Protein", 0.8, "g"},
		{"Carbohydrate", 8, "g"},
		{"Fat", 0.2, "g"},
	}, "veg"},
	{21, "Spinach Cooked", 34, 4, 5, 0.9, []Nutrition{
		{"Calories", 34, "kcal"},
		{"Protein", 4, "g"},
		{"Carbohydrate", 5, "g"},
		{"Fat", 0.9, "g"},
	}, "veg"},
	{22, "Fenugreek Leaves Cooked", 50, 4, 6, 1, []Nutrition{
		{"Calories", 50, "kcal"},
		{"Protein", 4, "g"},
		{"Carbohydrate", 6, "g"},
		{"Fat", 1, "g"},
	}, "veg"},
	{23, "Cucumber Raw", 15, 0.7, 4, 0.1, []Nutrition{
		{"Calories", 15, "kcal"},
		{"Protein", 0.7, "g"},
		{"Carbohydrate", 4, "g"},
		{"Fat", 0.1, "g"},
	}, "veg"},
	{24, "Tomato Raw", 18, 0.9, 4, 0.2, []Nutrition{
		{"Calories", 18, "kcal"},
		{"Protein", 0.9, "g"},
		{"Carbohydrate", 4, "g"},
		{"Fat", 0.2, "g"},
	}, "veg"},
	{25, "Paneer Raw", 265, 18, 3, 20, []Nutrition{
		{"Calories", 265, "kcal"},
		{"Protein", 18, "g"},
		{"Carbohydrate", 3, "g"},
		{"Fat", 20, "g"},
	}, "protein"},
	{26, "Moong Dal Cooked", 105, 7, 18, 0.4, []Nutrition{
		{"Calories", 105, "kcal"},
		{"Protein", 7, "g"},
		{"Carbohydrate", 18, "g"},
		{"Fat", 0.4, "g"},
	}, "protein"},
	{27, "Chickpeas Boiled", 164, 8.9, 27.4, 2.6, []Nutrition{
		{"Calories", 164, "kcal"},
		{"Protein", 8.9, "g"},
		{"Carbohydrate", 27.4, "g"},
		{"Fat", 2.6, "g"},
	}, "protein"},
	{28, "Rohu Fish Cooked", 90, 18, 0, 1.5, []Nutrition{
		{"Calories", 90, "kcal"},
		{"Protein", 18, "g"},
		{"Carbohydrate", 0, "g"},
		{"Fat", 1.5, "g"},
	}, "protein"},
	{29, "Mutton Cooked", 234, 33.4, 0, 11, []Nutrition{
		{"Calories", 234, "kcal"},
		{"Protein", 33.4, "g"},
		{"Carbohydrate", 0, "g"},
		{"Fat", 11, "g"},
	}, "protein"},
	{30, "Basmati Rice Cooked", 130, 2.7, 28, 0.3, []Nutrition{
		{"Calories", 130, "kcal"},
		{"Protein", 2.7, "g"},
		{"Carbohydrate", 28, "g"},
		{"Fat", 0.3, "g"},
	}, "starch"},
	{31, "Whole Wheat Chapati", 299, 7.85, 46, 9.3, []Nutrition{
		{"Calories", 299, "kcal"},
		{"Protein", 7.85, "g"},
		{"Carbohydrate", 46, "g"},
		{"Fat", 9.3, "g"},
	}, "starch"},
	{32, "Ragi Cooked", 165, 3.9, 33, 1.9, []Nutrition{
		{"Calories", 165, "kcal"},
		{"Protein", 3.9, "g"},
		{"Carbohydrate", 33, "g"},
		{"Fat", 1.9, "g"},
	}, "starch"},
	{33, "Banana Raw", 89, 1.1, 22.8, 0.3, []Nutrition{
		{"Calories", 89, "kcal"},
		{"Protein", 1.1, "g"},
		{"Carbohydrate", 22.8, "g"},
		{"Fat", 0.3, "g"},
	}, "fruit"},
	{34, "Guava Raw", 68, 2.55, 14, 1, []Nutrition{
		{"Calories", 68, "kcal"},
		{"Protein", 2.55, "g"},
		{"Carbohydrate", 14, "g"},
		{"Fat", 1, "g"},
	}, "fruit"},
	{35, "Mango Raw", 60, 0.8, 15, 0.4, []Nutrition{
		{"Calories", 60, "kcal"},
		{"Protein", 0.8, "g"},
		{"Carbohydrate", 15, "g"},
		{"Fat", 0.4, "g"},
	}, "fruit"},
	{36, "Pomegranate Raw", 83, 1.7, 18.7, 1.2, []Nutrition{
		{"Calories", 83, "kcal"},
		{"Protein", 1.7, "g"},
		{"Carbohydrate", 18.7, "g"},
		{"Fat", 1.2, "g"},
	}, "fruit"},
	{37, "Okra Cooked", 35, 1.9, 7.9, 0.3, []Nutrition{
		{"Calories", 35, "kcal"},
		{"Protein", 1.9, "g"},
		{"Carbohydrate", 7.9, "g"},
		{"Fat", 0.3, "g"},
	}, "veg"},
	{38, "Bitter Gourd Cooked", 30, 2, 6, 0.2, []Nutrition{
		{"Calories", 30, "kcal"},
		{"Protein", 2, "g"},
		{"Carbohydrate", 6, "g"},
		{"Fat", 0.2, "g"},
	}, "veg"},
	{39, "Drumstick Pods Cooked", 37, 2.1, 8.5, 0.2, []Nutrition{
		{"Calories", 37, "kcal"},
		{"Protein", 2.1, "g"},
		{"Carbohydrate", 8.5, "g"},
		{"Fat", 0.2, "g"},
	}, "veg"},
	{40, "Green Beans Cooked", 35, 1.9, 7.9, 0.3, []Nutrition{
		{"Calories", 35, "kcal"},
		{"Protein", 1.9, "g"},
		{"Carbohydrate", 7.9, "g"},
		{"Fat", 0.3, "g"},
	}, "veg"},
}

var proteins []BaseFood
var starches []BaseFood
var fruits []BaseFood
var veggies []BaseFood

func init() {
	for _, f := range foods {
		switch f.Category {
		case "protein":
			proteins = append(proteins, f)
		case "starch":
			starches = append(starches, f)
		case "fruit":
			fruits = append(fruits, f)
		case "veg":
			veggies = append(veggies, f)
		}
	}
}

func getMeal(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	calStr := r.Form.Get("calories")
	availStr := r.Form.Get("available")

	calories, err := strconv.Atoi(calStr)
	if err != nil || calories <= 0 {
		http.Error(w, "Invalid calories parameter", http.StatusBadRequest)
		return
	}

	var availableIDs []int
	if availStr != "" {
		idStrs := strings.Split(availStr, ",")
		for _, idStr := range idStrs {
			id, err := strconv.Atoi(strings.TrimSpace(idStr))
			if err == nil {
				availableIDs = append(availableIDs, id)
			}
		}
	}

	// Filter categories
	protFiltered := filterByAvailable(proteins, availableIDs)
	starchFiltered := filterByAvailable(starches, availableIDs)
	fruitFiltered := filterByAvailable(fruits, availableIDs)
	vegFiltered := filterByAvailable(veggies, availableIDs)

	if len(protFiltered) == 0 || len(starchFiltered) == 0 || len(fruitFiltered) == 0 || len(vegFiltered) < 2 {
		http.Error(w, "Insufficient available items for balanced meal", http.StatusBadRequest)
		return
	}

	rand.Seed(time.Now().UnixNano())

	// Pick items
	protFood := protFiltered[rand.Intn(len(protFiltered))]
	starchFood := starchFiltered[rand.Intn(len(starchFiltered))]
	fruitFood := fruitFiltered[rand.Intn(len(fruitFiltered))]

	vegIdx1 := rand.Intn(len(vegFiltered))
	vegIdx2 := rand.Intn(len(vegFiltered))
	if vegIdx2 == vegIdx1 {
		vegIdx2 = (vegIdx1 + 1) % len(vegFiltered)
	}
	veg1Food := vegFiltered[vegIdx1]
	veg2Food := vegFiltered[vegIdx2]

	// Base portions by category
	basePortions := map[string]float64{
		"protein": 120,
		"starch":  150,
		"fruit":   100,
		"veg":     100,
	}

	// Compute total cal
	totalCal := 0.0
	selectedFoods := []BaseFood{protFood, starchFood, fruitFood, veg1Food, veg2Food}
	categories := []string{"protein", "starch", "fruit", "veg", "veg"}
	for i, food := range selectedFoods {
		portion := basePortions[categories[i]]
		totalCal += (portion / 100.0) * food.CaloriesPer100g
	}

	if totalCal == 0 {
		http.Error(w, "Error calculating calories", http.StatusInternalServerError)
		return
	}

	scale := float64(calories) / totalCal

	// Generate meal items
	meal := []MealItem{}
	totals := make(map[string]float64)
	for i, food := range selectedFoods {
		portion := basePortions[categories[i]] * scale
		nutrs := scaleNutritions(food.NutritionsPer100g, portion/100.0)
		meal = append(meal, MealItem{
			Name:       food.Name,
			Portion:    portion,
			Nutritions: nutrs,
		})
		// Sum totals
		for _, nutr := range nutrs {
			totals[nutr.Name] += nutr.Amount
		}
	}

	// Convert totals to []Nutrition
	totalNutrs := []Nutrition{}
	for name, amount := range totals {
		unit := getUnitForName(name)
		totalNutrs = append(totalNutrs, Nutrition{
			Name:   name,
			Amount: amount,
			Unit:   unit,
		})
	}

	response := MealResponse{
		Meal:  meal,
		Total: totalNutrs,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func filterByAvailable(category []BaseFood, avail []int) []BaseFood {
	if len(avail) == 0 {
		return category
	}
	filtered := []BaseFood{}
	for _, f := range category {
		for _, a := range avail {
			if f.ID == a {
				filtered = append(filtered, f)
				break
			}
		}
	}
	return filtered
}

func getUnitForName(name string) Unit {
	if name == "Calories" {
		return "kcal"
	}
	return "g"
}

func scaleNutritions(per100g []Nutrition, scale float64) []Nutrition {
	scaled := make([]Nutrition, len(per100g))
	for i, n := range per100g {
		scaled[i] = Nutrition{
			Name:   n.Name,
			Amount: n.Amount * scale,
			Unit:   n.Unit,
		}
	}
	return scaled
}

func main() {
	http.HandleFunc("/meal", getMeal)
	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
