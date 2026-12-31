package messages

import (
	"fmt"

	"picochat/console"
	"picochat/limits"
	"picochat/utils"
)

const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

type Message struct {
	Role      string   `json:"role"`
	Content   string   `json:"content"`
	Images    []string `json:"images,omitempty"` ////IMAGES
	Reasoning string   `json:"-"`
}

type ChatHistory struct {
	Messages          []Message
	MaxContext        int
	MaxContextReached bool
}

// NewHistory creates a new ChatHistory with a system prompt and maximum context size.
//
// Parameters:
//
//	systemPrompt (string) - The system prompt as specified in the config file
//	maxContext (int)      - Maximum number of messages in the chat session
//
// Returns:
//
//	*ChatHistory
func NewHistory(systemPrompt string, maxContext int) *ChatHistory {
	return &ChatHistory{
		Messages:   []Message{{Role: RoleSystem, Content: systemPrompt}},
		MaxContext: maxContext,
	}
}

// ModifySystemPrompt adds additional info to the system prompt, e.g., skills.
//
// Parameters:
//
//	systemPrompt (string) - the current system prompt as defined in the config
//	content (string)      - the text to be concatenated to the system prompt.
//
// Returns:
//
//	error - error if any
func (h *ChatHistory) ModifySystemPrompt(systemPrompt, content string) error {
	if h.Len() == 0 {
		return fmt.Errorf("history is empty")
	}
	if h.Messages[0].Role != RoleSystem {
		return fmt.Errorf("first history message is not a system message")
	}

	h.Messages[0].Content = systemPrompt + content
	return nil
}

// Add appends a message with the specified role and content to the history.
// It handles role validation and compression.
//
// Parameters:
//
//	role (string)      - Role of the stored message (System, User, Assistant)
//	reasoning (string) - Reasoning body (if separate from message)
//	content (string)   - Message body
//	image (string)     - Image as base64 encoded string
//
// Returns:
//
//	error
func (h *ChatHistory) add(role, reasoning, content, image string) error {
	switch role {
	case RoleSystem, RoleUser, RoleAssistant:
		if role != RoleAssistant {
			// safety net - just in case
			reasoning = ""
		}

		////IMAGES
		var images []string
		if image != "" {
			mime, err := utils.GetMimeType(image)
			if err != nil {
				return err
			}
			b64, err := utils.ImageToBase64(image)
			if err != nil {
				return fmt.Errorf("convert image to base64 failed: %w", err)
			}
			imageData := fmt.Sprintf("data:%s;base64,%s", mime, b64)
			images = append(images, imageData)
		}

		h.Messages = append(h.Messages, Message{Role: role, Reasoning: reasoning, Content: content, Images: images})
		h.compress()

		return nil
	default:
		return fmt.Errorf("invalid role %q", role)
	}
}

func (h *ChatHistory) AddUser(content, image string) error {
	return h.add(RoleUser, "", content, image)
}

func (h *ChatHistory) AddAssistant(reasoning, content string) error {
	return h.add(RoleAssistant, reasoning, content, "")
}

// DiscardLastAssistant removes the last assistant message from the history if present.
//
// Parameters:
//
//	none
//
// Returns:
//
//	none
func (h *ChatHistory) DiscardLastAssistant() {
	if h.IsEmpty() {
		return
	}

	if h.CheckIfLastEntryIsRole(RoleAssistant) {
		h.Messages = h.Messages[:h.Len()-1]
	}
}

// Trim truncates the history above the given index and keeps entries
// from 0 up to and including index.
//
// Parameters:
//
//	index (int) - last index to keep
//
// Returns:
//
//	bool - true if the history was truncated/kept successfully, false for invalid index
func (h *ChatHistory) Trim(index int) bool {
	if _, err := h.GetByIndex(index); err != nil {
		return false
	}

	h.Messages = h.Messages[:index+1]
	h.MaxContextReached = h.Len() >= h.MaxContext
	return true
}

// Get returns the slice of messages in the history.
//
// Parameters:
//
//	none
//
// Returns:
//
//	[]Message - Array of struct containing the full message history
func (h *ChatHistory) Get() []Message {
	return h.Messages
}

// GetLast returns the most recent message.
//
// Parameters:
//
//	none
//
// Returns:
//
//	Message - Struct containing the last message in the history session
func (h *ChatHistory) GetLast() Message {
	return h.Messages[h.Len()-1]
}

// GetLastRole searches backward for the last message with the specified
// role and returns it along with a boolean indicating success.
//
// Parameters:
//
//	role (string) - Role of the message (System, User, Assistant)
//
// Returns:
//
//	Message - Struct containing the message
//	bool    - Status if the search was successful (true or false)
func (h *ChatHistory) GetLastRole(role string) (Message, bool) {
	for i := h.Len() - 1; i >= 0; i-- {
		if h.Messages[i].Role == role {
			return h.Messages[i], true
		}
	}
	return Message{}, false
}

// GetByIndex returns the message with the given index
//
// Parameters:
//
//	index (int) - the index of the message in the history
//
// Returns:
//
//	Message - Struct containing the message
//	error   - error if any
func (h *ChatHistory) GetByIndex(index int) (Message, error) {
	if index < 0 || index >= h.Len() {
		return Message{}, fmt.Errorf("index %d out of bounds", index)
	}

	return h.Messages[index], nil
}

// CheckIfLastEntryIsRole probes if the last history entry is  of
// the given role type.
//
// Parameters:
//
//	role (string) - Role of the message (System, User, Assistant)
//
// Returns:
//
//	bool - Status if the role does match
func (h *ChatHistory) CheckIfLastEntryIsRole(role string) bool {
	return h.GetLast().Role == role
}

// Replace replaces the entire message slice with newMessages.
//
// Parameters:
//
//	newMessages []Message
//
// Returns:
//
//	none
func (h *ChatHistory) Replace(newMessages []Message) {
	h.Messages = newMessages
}

// Compact reduces the history to the system prompt, a summary request, and the
// last assistant message.
//
// Returns:
//
//	error - error if the history cannot be compacted
func (h *ChatHistory) Compact() error {
	if h.Len() == 0 {
		return fmt.Errorf("history is empty")
	}

	lastAssistant, found := h.GetLastRole(RoleAssistant)
	if !found {
		return fmt.Errorf("history does not contain an assistant message")
	}

	systemPrompt := h.Messages[0]
	if systemPrompt.Role != RoleSystem {
		return fmt.Errorf("first history message is not a system message")
	}

	h.Messages = []Message{
		systemPrompt,
		{Role: RoleUser, Content: "Summary of the conversation."},
		lastAssistant,
	}
	h.MaxContextReached = h.Len() >= h.MaxContext
	return nil
}

// ClearExceptSystemPrompt removes all messages except the system prompt
//
// Parameters:
//
//	none
//
// Returns:
//
//	none
func (h *ChatHistory) ClearExceptSystemPrompt() {
	// This is a special case of Trim
	_ = h.Trim(0)
}

// SetContextSize sets the maximum context size and trims history if necessary.
//
// Parameters:
//
//	max (int) - new maximum context size for the current history session
//
// Returns:
//
//	error
func (h *ChatHistory) SetContextSize(max int) error {
	if max < limits.MinContext || max > limits.MaxContext {
		return fmt.Errorf("context size must be between %d and %d", limits.MinContext, limits.MaxContext)
	}
	if h.MaxContext == max {
		h.MaxContextReached = h.Len() >= h.MaxContext
		return nil
	}

	h.MaxContext = max
	h.trimToContextLimit()

	h.MaxContextReached = h.Len() >= h.MaxContext
	return nil
}

// trimToContextLimit trims the history to MaxContext while preserving
// the first message (system prompt).
//
// Parameters:
//
//	none
//
// Returns:
//
//	none
func (h *ChatHistory) trimToContextLimit() {
	max := h.MaxContext
	if h.Len() <= max {
		return
	}

	start := h.Len() - (max - 1)
	if start < 1 {
		start = 1
	}
	h.Messages = append([]Message{h.Messages[0]}, h.Messages[start:]...)
}

// compress reduces the history to the specified maximum number of messages,
// keeping the system prompt.
//
// Parameters:
//
//	none
//
// Returns:
//
//	none
func (h *ChatHistory) compress() {
	max := h.MaxContext
	if h.Len() < max {
		return
	}

	if !h.MaxContextReached && max > 3 {
		fmt.Println()
		console.Warn(fmt.Sprintf("Context size limit of %d reached.", max))
		h.MaxContextReached = true
	}

	h.trimToContextLimit()
}

// Len returns the number of messages in the history.
//
// Parameters:
//
//	none
//
// Returns:
//
//	int
func (h *ChatHistory) Len() int {
	return len(h.Messages)
}

// MaxCtx returns the maximum context size.
//
// Parameters:
//
//	none
//
// Returns:
//
//	int
func (h *ChatHistory) MaxCtx() int {
	return h.MaxContext
}

// IsEmpty checks if the history contains only the system prompt.
//
// Parameters:
//
//	none
//
// Returns:
//
//	bool
func (h *ChatHistory) IsEmpty() bool {
	return h.Len() == 1
}

// EstimateTokens estimates the total token count of the history.
//
// Parameters:
//
//	none
//
// Returns:
//
//	float64
func (h *ChatHistory) EstimateTokens() float64 {
	total := 0.0
	for _, msg := range h.Messages {
		// use full data (incl. reasoning) if available
		text := msg.Reasoning + msg.Content
		total += CalculateTokens(text)

		if len(msg.Images) > 0 && msg.Images[0] != "" {
			b64 := utils.StripDataURLPrefix(msg.Images[0])
			total += CalculateBase64Tokens(b64)
		}
	}

	return total
}

// CountImages returns the total number of loaded images in the current chat history.
//
// Parameters:
//
//	none
//
// Returns:
//
//	int - the total number of images
func (h *ChatHistory) CountImages() int {
	count := 0
	for _, msg := range h.Messages {
		count += len(msg.Images)
	}
	return count
}
