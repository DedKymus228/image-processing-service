package handlers

import (
	"log"
)

func (h *ImageHandler) StartUniversalHandler(count int) {
	for i := 0; i < count; i++ {
		go func(workerID int) {
			for task := range h.TaskQueue {
				log.Println("worker", workerID, "task", task)
				task()
				log.Println("worker", workerID, "task done")

			}
		}(i)
	}
}
