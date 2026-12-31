package messages

import (
	"fmt"
	"sync"
)

// MaxSessions is the maximum number of in-memory chat sessions.
const MaxSessions = 8

// SessionManager manages ordered chat histories and the currently active chat.
type SessionManager struct {
	mu           sync.RWMutex
	histories    []*ChatHistory
	active       int
	buffer       *ChatHistory
	bufferActive int
}

// NewSessionManager creates an empty session manager.
//
// Parameters:
//
//	none
//
// Returns:
//
//	*SessionManager - an empty session manager
func NewSessionManager() *SessionManager {
	return &SessionManager{active: -1, bufferActive: -1}
}

// BackupActive stores a deep copy of the active history for a transactional
// operation. A previous backup must be committed or restored first.
func (sm *SessionManager) BackupActive() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.active < 0 || sm.active >= len(sm.histories) {
		return fmt.Errorf("no active session")
	}
	if sm.buffer != nil {
		return fmt.Errorf("active history backup already exists")
	}

	source := sm.histories[sm.active]
	sm.buffer = &ChatHistory{
		Messages:          cloneMessages(source.Messages),
		MaxContext:        source.MaxContext,
		MaxContextReached: source.MaxContextReached,
	}
	sm.bufferActive = sm.active
	return nil
}

// RestoreActive restores the active history from the current backup.
func (sm *SessionManager) RestoreActive() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.buffer == nil {
		return fmt.Errorf("no active history backup exists")
	}
	if sm.active != sm.bufferActive || sm.active < 0 || sm.active >= len(sm.histories) {
		return fmt.Errorf("active session changed while history was backed up")
	}

	target := sm.histories[sm.active]
	target.Messages = cloneMessages(sm.buffer.Messages)
	target.MaxContext = sm.buffer.MaxContext
	target.MaxContextReached = sm.buffer.MaxContextReached
	sm.buffer = nil
	sm.bufferActive = -1
	return nil
}

// CommitBackup discards the current history backup after a successful
// transactional operation.
func (sm *SessionManager) CommitBackup() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.buffer = nil
	sm.bufferActive = -1
}

// Add registers an existing chat history and makes it active.
//
// Parameters:
//
//	history (*ChatHistory) - chat history to register
//
// Returns:
//
//	int   - the history's new zero-based slot index
//	error - error if the history is nil or the session limit is reached
func (sm *SessionManager) Add(history *ChatHistory) (int, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if history == nil {
		return -1, fmt.Errorf("cannot add nil session")
	}
	if len(sm.histories) >= MaxSessions {
		return -1, fmt.Errorf("maximum of %d sessions reached", MaxSessions)
	}

	sm.histories = append(sm.histories, history)
	sm.active = len(sm.histories) - 1

	return sm.active, nil
}

// Create adds a new chat history and makes it active.
//
// Parameters:
//
//	systemPrompt (string) - system prompt for the new history
//	maxContext  (int)    - maximum context size for the new history
//
// Returns:
//
//	int   - the new chat's zero-based slot index
//	error - error if the session limit is reached
func (sm *SessionManager) Create(systemPrompt string, maxContext int) (int, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if len(sm.histories) >= MaxSessions {
		return -1, fmt.Errorf("maximum of %d sessions reached", MaxSessions)
	}

	history := NewHistory(systemPrompt, maxContext)
	sm.histories = append(sm.histories, history)
	sm.active = len(sm.histories) - 1

	return sm.active, nil
}

// Active returns the currently active chat history.
//
// Parameters:
//
//	none
//
// Returns:
//
//	*ChatHistory - the active chat history
//	error        - error if there is no active session
func (sm *SessionManager) Active() (*ChatHistory, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if sm.active < 0 || sm.active >= len(sm.histories) {
		return nil, fmt.Errorf("no active session")
	}

	return sm.histories[sm.active], nil
}

// ActiveIndex returns the zero-based index of the active chat.
//
// Parameters:
//
//	none
//
// Returns:
//
//	int - the active chat's zero-based index, or -1 if no chat is active
func (sm *SessionManager) ActiveIndex() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	return sm.active
}

// Get returns the chat history at the given zero-based slot index.
//
// Parameters:
//
//	index (int) - zero-based slot index
//
// Returns:
//
//	*ChatHistory - the chat history at the requested index
//	error        - error if the index is out of bounds
func (sm *SessionManager) Get(index int) (*ChatHistory, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if index < 0 || index >= len(sm.histories) {
		return nil, fmt.Errorf("session index %d out of bounds", index+1)
	}

	return sm.histories[index], nil
}

// List returns the chat histories in stable slot order.
//
// Parameters:
//
//	none
//
// Returns:
//
//	[]*ChatHistory - a copy of the chat history slots
func (sm *SessionManager) List() []*ChatHistory {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	return append([]*ChatHistory(nil), sm.histories...)
}

// Switch makes the chat at the given zero-based slot index active.
//
// Parameters:
//
//	index (int) - zero-based slot index
//
// Returns:
//
//	error - error if the index is out of bounds
func (sm *SessionManager) Switch(index int) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if index < 0 || index >= len(sm.histories) {
		return fmt.Errorf("session index %d out of bounds", index+1)
	}

	sm.active = index
	return nil
}

// Copy creates a new active chat containing a complete copy of the current chat.
// If messageIndex is provided, the copied history is trimmed through that index.
//
// Parameters:
//
//	messageIndex (*int) - optional inclusive upper message index to retain
//
// Returns:
//
//	int   - the new chat's zero-based slot index
//	error - error if there is no active session, the session limit is reached, or the message index is invalid
func (sm *SessionManager) Copy(messageIndex *int) (int, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.active < 0 || sm.active >= len(sm.histories) {
		return -1, fmt.Errorf("no active session")
	}
	if len(sm.histories) >= MaxSessions {
		return -1, fmt.Errorf("maximum of %d sessions reached", MaxSessions)
	}

	source := sm.histories[sm.active]
	if messageIndex != nil {
		if _, err := source.GetByIndex(*messageIndex); err != nil {
			return -1, err
		}
	}

	copied := &ChatHistory{
		Messages:          cloneMessages(source.Messages),
		MaxContext:        source.MaxContext,
		MaxContextReached: source.MaxContextReached,
	}
	if messageIndex != nil && !copied.Trim(*messageIndex) {
		return -1, fmt.Errorf("message index %d out of bounds", *messageIndex)
	}

	sm.histories = append(sm.histories, copied)
	sm.active = len(sm.histories) - 1

	return sm.active, nil
}

// cloneMessages creates a copy of the supplied messages and their image lists.
//
// Parameters:
//
//	source ([]Message) - messages to clone
//
// Returns:
//
//	[]Message - cloned messages
func cloneMessages(source []Message) []Message {
	cloned := make([]Message, len(source))
	copy(cloned, source)

	for i := range cloned {
		cloned[i].Images = append([]string(nil), source[i].Images...)
	}

	return cloned
}
