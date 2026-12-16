package prompter

//go:generate moq -rm -out prompter_mock.go . Prompter

// Prompter collects input from a person running gh.
type Prompter interface {
	// Select prompts the user to select an option from a list of options.
	Select(prompt string, defaultValue string, options []string) (int, error)
	// MultiSelect prompts the user to select one or more options from a list of options.
	MultiSelect(prompt string, defaults []string, options []string) ([]int, error)
	// MultiSelectWithSearch is MultiSelect with an added search option to the list,
	// prompting the user for text input to filter the options via the searchFunc.
	// Items selected in the search are persisted in the list after subsequent searches.
	// Items passed in persistentOptions are always shown in the list, even when not selected.
	// Unlike MultiSelect, MultiselectWithSearch returns the selected option strings,
	// not their indices, since the list of options is dynamic.
	// The searchFunc has the signature: func(query string) MultiSelectSearchResult.
	// In the returned MultiSelectSearchResult, Keys are the values eventually returned by MultiSelectWithSearch and Labels are what is shown to the user in the prompt.
	MultiSelectWithSearch(prompt, searchPrompt string, defaults []string, persistentOptions []string, searchFunc func(string) MultiSelectSearchResult) ([]string, error)
	// Input prompts the user to enter a string value.
	Input(prompt string, defaultValue string) (string, error)
	// Password prompts the user to enter a password.
	Password(prompt string) (string, error)
	// Confirm prompts the user to confirm an action.
	Confirm(prompt string, defaultValue bool) (bool, error)

	// AuthToken prompts the user to enter an authentication token.
	AuthToken() (string, error)
	// ConfirmDeletion prompts the user to confirm deletion of a resource by
	// typing the requiredValue.
	ConfirmDeletion(requiredValue string) error
	// InputHostname prompts the user to enter a hostname.
	InputHostname() (string, error)
	// MarkdownEditor prompts the user to edit a markdown document in an editor.
	// If blankAllowed is true, the user can skip the editor and an empty string
	// will be returned.
	MarkdownEditor(prompt string, defaultValue string, blankAllowed bool) (string, error)
}

// MultiSelectSearchResult is one page of options from a MultiSelectWithSearch searchFunc.
type MultiSelectSearchResult struct {
	Keys        []string
	Labels      []string
	MoreResults int
	Err         error
}
