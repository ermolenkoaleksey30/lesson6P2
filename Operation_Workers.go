package main

import (
	"errors"
)

func FindWork(workers []Employee, name string) (Employee, error) {
	for _, v := range workers {
		if v.Name == name {
			return v, nil
		}
	}
	return Employee{}, errors.New("Сотрудник не найденЙ!!")
}

func SredAgeWorkers(workers []Employee) float64 {
	var count float64
	kol_workers := len(workers)
	for _, v := range workers {
		count += float64(v.Age)
	}
	return count / float64(kol_workers)
}
