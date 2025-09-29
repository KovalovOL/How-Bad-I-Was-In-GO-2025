package internal

import (
	"encoding/json"
	"fmt"
	"os"
)

type Item struct {
	Key string
	Value bool
}

type Config struct {
	SaveFilePath string
}


func GetConfigSettings() (Config, error){
	configPath := "config.json"
	data, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, fmt.Errorf("FailedToOpenFile %s: %w", configPath, err)
	}

	cfg := Config{}
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return Config{}, fmt.Errorf("FailedToDeserializeFile %s: %w", configPath, err)			
	}

	return cfg, nil
}

func getSaveFilePath() (string, error){
	cfg, err := GetConfigSettings()
	if err != nil {
		return "", fmt.Errorf("FailedToGetConfigSettings %s: %w", "config.json", err)
	}
	saveFilePath := cfg.SaveFilePath
	return  saveFilePath, nil
}


func saveToFile(items []Item) error {
	saveFilePath, err := getSaveFilePath()
	if err != nil {
		return fmt.Errorf("FailedToGetSaveFilePath: %w", err)
	}

	jsonData, err := json.MarshalIndent(items, "", " ")
	if err != nil {
		return fmt.Errorf("FailedToMarshalItems: %w", err)
	}

	if err := os.WriteFile(saveFilePath, jsonData, 0644); err != nil {
		return fmt.Errorf("FailedToSaveData: %w", err)
	}

	return  nil
}



func GetAllItems() ([]Item, error) {
	saveFilePath, err := getSaveFilePath()
	if err != nil {
		return []Item{}, fmt.Errorf("FailedToGetSaveFilePath: %w", err)
	}
	
	data, err := os.ReadFile(saveFilePath)
	if err != nil {
		return []Item{}, fmt.Errorf("FailedToReadFile %s %w", saveFilePath, err)
	}
	
	var items []Item
	if err := json.Unmarshal(data, &items); err != nil {
		return []Item{}, fmt.Errorf("FailedToUnmarshlData: %w", err)
	}

	return items, nil
}


func GetItem(key string) (Item, error) {
	items, err := GetAllItems()
	if err != nil {
		return Item{},fmt.Errorf("FailedToGetAllItems: %w", err)
	}

	for _, item := range items {
		if item.Key == key {
			return item, nil
		}
	}
	return Item{}, fmt.Errorf("Item %s not found", key)
}


func AddValue(key string, value bool) (Item, error){

	items, err := GetAllItems()
	if err != nil {
		return Item{}, fmt.Errorf("FailedToGetAllItems: %w", err)
	}
	item := Item{Key: key, Value: value}

	_, err = GetItem(key)
	if err != nil {
		items = append(items, item)
	} else {
		return Item{}, fmt.Errorf("ItemAlradyExist: %s", key)
	}

	err = saveToFile(items)
	if err != nil {
		return Item{}, fmt.Errorf("FailedToSaveToFile: %w", err)
	}

	return item, nil
}

func ChangeValue(key string, newValue bool) (Item, error) {
	items, err := GetAllItems()
	if err != nil {
		return Item{}, fmt.Errorf("FailedToGetAllItems: %w", err)
	}

	for i, item := range items {
		if item.Key == key {
			items[i].Value = newValue
			if err = saveToFile(items); err != nil {
				return Item{}, fmt.Errorf("FailedToChangeItem: %w", err)
			}

			return item, nil
		}
	}
	return Item{}, fmt.Errorf("ItamHaveNotBeenFound key: %s", key)
}

func DeleteValue(key string) (Item, error) {
	items, err := GetAllItems()
	if err != nil {
		return Item{}, fmt.Errorf("FailedToGetAllItems: %w", err)
	}

	for i, item := range items {
		if item.Key == key {
			items = append(items[:i], items[i+1:]...)
			if err = saveToFile(items); err != nil {
				return Item{}, fmt.Errorf("FailedToChangeItem: %w", err)
			}
			return item, nil
		}
	}
	return Item{}, fmt.Errorf("ItamHaveNotBeenFound key: %s", key)
}