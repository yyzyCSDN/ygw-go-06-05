package main

import (
	"context"
	"fmt"
	"time"

	"example.com/ygw-go-06-05"
)

func main() {
	service, err := reportdeadline.NewService([]reportdeadline.Stage{reportdeadline.TemplateStage{}, reportdeadline.ParameterStage{}, reportdeadline.FooterStage{Text: "generated"}}, time.Now)
	if err != nil {
		panic(err)
	}
	request := reportdeadline.Request{ID: "demo", Tenant: "acme", Template: "Monthly Report", Parameters: map[string]string{"month": "August"}, Budget: time.Second}
	if err := service.Submit(context.Background(), request); err != nil {
		panic(err)
	}
	if err := service.RunNext(context.Background()); err != nil {
		panic(err)
	}
	job, _ := service.Job(context.Background(), request.ID)
	fmt.Printf("report %s is %s with %d sections\n", request.ID, job.Status, len(job.Result.Sections))
}
