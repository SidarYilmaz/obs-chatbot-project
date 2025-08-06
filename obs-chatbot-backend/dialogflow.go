package main

import (
	"context"
	"fmt"

	dialogflow "cloud.google.com/go/dialogflow/apiv2"
	"cloud.google.com/go/dialogflow/apiv2/dialogflowpb"
	"google.golang.org/api/option"
)


func DetectIntentText(projectID, sessionID, text, languageCode string) (string, error) {
	ctx := context.Background()

	
	sessionClient, err := dialogflow.NewSessionsClient(ctx, option.WithCredentialsFile("./../credentials.json"))
	if err != nil {
		return "", fmt.Errorf("NewSessionsClient hatası: %w", err)
	}
	defer sessionClient.Close()

	
	sessionPath := fmt.Sprintf("projects/%s/agent/sessions/%s", projectID, sessionID)
	textInput := &dialogflowpb.TextInput{Text: text, LanguageCode: languageCode}
	queryInput := &dialogflowpb.QueryInput{
		Input: &dialogflowpb.QueryInput_Text{Text: textInput},
	}

	
	request := &dialogflowpb.DetectIntentRequest{
		Session:    sessionPath,
		QueryInput: queryInput,
	}

	response, err := sessionClient.DetectIntent(ctx, request)
	if err != nil {
		return "", fmt.Errorf("DetectIntent hatası: %w", err)
	}

	
	queryResult := response.GetQueryResult()
	if queryResult.Intent == nil {
		return "Default Fallback Intent", nil 
	}

	
	return queryResult.Intent.DisplayName, nil
}