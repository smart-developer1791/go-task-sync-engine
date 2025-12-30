package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"sync"
	"time"
)

// ============================================================================
// MODELS - Core data structures for the application
// ============================================================================

// Task represents a single kanban task with metadata
type Task struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"` // Possible values: "todo", "progress", "done"
	Priority  string    `json:"priority"` // Possible values: "low", "medium", "high"
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

// Store is a thread-safe in-memory storage for tasks and SSE clients
type Store struct {
	sync.RWMutex
	tasks   map[string]*Task
	clients map[chan string]bool // Active SSE connections
}

// Global store instance - in production, consider dependency injection
var store = &Store{
	tasks:   make(map[string]*Task),
	clients: make(map[chan string]bool),
}

// ============================================================================
// SSE (Server-Sent Events) - Real-time updates to all connected clients
// ============================================================================

// broadcast sends an event message to all connected SSE clients
func (s *Store) broadcast(event string) {
	s.RLock()
	defer s.RUnlock()
	for client := range s.clients {
		select {
		case client <- event:
			// Message sent successfully
		default:
			// Client buffer full, skip to prevent blocking
		}
	}
}

// subscribe creates a new SSE channel for a client
func (s *Store) subscribe() chan string {
	ch := make(chan string, 10) // Buffered channel to prevent blocking
	s.Lock()
	s.clients[ch] = true
	s.Unlock()
	return ch
}

// unsubscribe removes a client channel and cleans up resources
func (s *Store) unsubscribe(ch chan string) {
	s.Lock()
	delete(s.clients, ch)
	s.Unlock()
	close(ch)
}

// ============================================================================
// HELPERS - Utility functions
// ============================================================================

// getRandomColor returns a random color for new tasks
func getRandomColor() string {
	colors := []string{"emerald", "blue", "amber", "rose", "violet", "cyan", "indigo", "pink"}
	return colors[time.Now().UnixNano()%int64(len(colors))]
}

// generateID creates a unique identifier based on timestamp
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// ============================================================================
// HTTP HANDLERS - API endpoints for the application
// ============================================================================

func main() {
	// Initialize with demo data for first-time users
	seedDemoData()

	// Route definitions
	http.HandleFunc("/", handleIndex)           // Serve main UI
	http.HandleFunc("/api/tasks", handleTasks)  // GET: list, POST: create
	http.HandleFunc("/api/tasks/move", handleMove)     // POST: change task status
	http.HandleFunc("/api/tasks/update", handleUpdate) // POST: update task details
	http.HandleFunc("/api/tasks/delete", handleDelete) // POST: remove task
	http.HandleFunc("/events", handleSSE)              // SSE endpoint

	fmt.Println("🚀 Server started: http://localhost:8080")
	fmt.Println("📋 Open in multiple tabs to see real-time sync!")
	http.ListenAndServe(":8080", nil)
}

// seedDemoData populates the store with example tasks
func seedDemoData() {
	demoTasks := []Task{
		{ID: "1", Title: "Learn Go fundamentals", Status: "done", Priority: "high", Color: "emerald", CreatedAt: time.Now().Add(-48 * time.Hour)},
		{ID: "2", Title: "Build REST API", Status: "progress", Priority: "high", Color: "blue", CreatedAt: time.Now().Add(-24 * time.Hour)},
		{ID: "3", Title: "Write unit tests", Status: "todo", Priority: "medium", Color: "amber", CreatedAt: time.Now().Add(-12 * time.Hour)},
		{ID: "4", Title: "Deploy to production", Status: "todo", Priority: "low", Color: "rose", CreatedAt: time.Now()},
		{ID: "5", Title: "Setup CI/CD pipeline", Status: "todo", Priority: "medium", Color: "violet", CreatedAt: time.Now()},
	}
	for _, t := range demoTasks {
		task := t // Create new variable to avoid pointer issues
		store.tasks[task.ID] = &task
	}
}

// handleIndex serves the main HTML page
func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	tmpl.Execute(w, nil)
}

// handleTasks handles GET (list all) and POST (create new) requests
func handleTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "POST":
		var task Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		// Set default values for new task
		task.ID = generateID()
		task.CreatedAt = time.Now()
		task.Color = getRandomColor()
		if task.Status == "" {
			task.Status = "todo"
		}
		if task.Priority == "" {
			task.Priority = "medium"
		}

		store.Lock()
		store.tasks[task.ID] = &task
		store.Unlock()

		store.broadcast("update")
		json.NewEncoder(w).Encode(task)

	case "GET":
		store.RLock()
		tasks := make([]*Task, 0, len(store.tasks))
		for _, t := range store.tasks {
			tasks = append(tasks, t)
		}
		store.RUnlock()
		json.NewEncoder(w).Encode(tasks)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleMove changes a task's status (column)
func handleMove(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Validate status value
	validStatuses := map[string]bool{"todo": true, "progress": true, "done": true}
	if !validStatuses[req.Status] {
		http.Error(w, "Invalid status", http.StatusBadRequest)
		return
	}

	store.Lock()
	if task, exists := store.tasks[req.ID]; exists {
		task.Status = req.Status
	}
	store.Unlock()

	store.broadcast("update")
	w.WriteHeader(http.StatusOK)
}

// handleUpdate modifies task title and priority
func handleUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		Priority string `json:"priority"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	store.Lock()
	if task, exists := store.tasks[req.ID]; exists {
		if req.Title != "" {
			task.Title = req.Title
		}
		if req.Priority != "" {
			task.Priority = req.Priority
		}
	}
	store.Unlock()

	store.broadcast("update")
	w.WriteHeader(http.StatusOK)
}

// handleDelete removes a task from the store
func handleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	store.Lock()
	delete(store.tasks, req.ID)
	store.Unlock()

	store.broadcast("update")
	w.WriteHeader(http.StatusOK)
}

// handleSSE establishes a Server-Sent Events connection
func handleSSE(w http.ResponseWriter, r *http.Request) {
	// Set headers for SSE
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Subscribe this client to updates
	ch := store.subscribe()
	defer store.unsubscribe(ch)

	// Send initial ping to confirm connection
	fmt.Fprintf(w, "data: connected\n\n")
	w.(http.Flusher).Flush()

	// Keep connection open and stream events
	for {
		select {
		case msg := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", msg)
			w.(http.Flusher).Flush()
		case <-r.Context().Done():
			// Client disconnected
			return
		}
	}
}

// ============================================================================
// TEMPLATE - Embedded HTML with Tailwind CSS
// ============================================================================

var tmpl = template.Must(template.New("index").Parse(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Task Board | Go + Tailwind</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <style>
        /* Custom animations and transitions */
        .task-card { 
            transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1); 
        }
        .task-card:hover { 
            transform: translateY(-3px) scale(1.02); 
            box-shadow: 0 10px 40px -10px rgba(0,0,0,0.3);
        }
        .task-card:active { 
            transform: scale(0.98); 
        }
        .column { 
            min-height: 450px; 
        }
        @keyframes slideIn { 
            from { opacity: 0; transform: translateY(-10px); } 
            to { opacity: 1; transform: translateY(0); } 
        }
        @keyframes pulse { 
            0%, 100% { opacity: 1; } 
            50% { opacity: 0.5; } 
        }
        .animate-in { 
            animation: slideIn 0.3s ease-out; 
        }
        .drag-over { 
            background: rgba(99, 102, 241, 0.15) !important; 
            border-color: #818cf8 !important; 
            transform: scale(1.01);
        }
        .dragging {
            opacity: 0.5;
            transform: rotate(3deg);
        }
        /* Priority indicators */
        .priority-high { border-left: 3px solid #ef4444; }
        .priority-medium { border-left: 3px solid #f59e0b; }
        .priority-low { border-left: 3px solid #22c55e; }
        /* Scrollbar styling */
        ::-webkit-scrollbar { width: 6px; }
        ::-webkit-scrollbar-track { background: rgba(255,255,255,0.05); border-radius: 3px; }
        ::-webkit-scrollbar-thumb { background: rgba(255,255,255,0.2); border-radius: 3px; }
        ::-webkit-scrollbar-thumb:hover { background: rgba(255,255,255,0.3); }
    </style>
</head>
<body class="bg-gradient-to-br from-slate-900 via-purple-900 to-slate-900 min-h-screen">
    <div class="container mx-auto px-4 py-8 max-w-7xl">
        
        <!-- Header Section -->
        <header class="text-center mb-8">
            <h1 class="text-4xl md:text-5xl font-bold text-white mb-2">
                <span class="bg-clip-text text-transparent bg-gradient-to-r from-cyan-400 via-purple-400 to-pink-400">
                    ✨ Task Board
                </span>
            </h1>
            <p class="text-slate-400">Real-time Kanban with SSE • Built with Go + Tailwind</p>
            <div id="status" class="mt-3 inline-flex items-center gap-2 px-3 py-1 rounded-full bg-emerald-500/20 border border-emerald-500/30">
                <span class="w-2 h-2 bg-emerald-400 rounded-full animate-pulse"></span>
                <span class="text-sm text-emerald-400">Connected</span>
            </div>
        </header>

        <!-- Add Task Form -->
        <div class="max-w-2xl mx-auto mb-8">
            <form id="taskForm" class="flex flex-col sm:flex-row gap-3">
                <input type="text" id="taskInput" placeholder="What needs to be done?" 
                    class="flex-1 px-5 py-3.5 rounded-xl bg-white/10 border border-white/20 text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-purple-500/50 focus:border-purple-500/50 backdrop-blur-sm text-lg"
                    autocomplete="off">
                <select id="priorityInput" 
                    class="px-4 py-3.5 rounded-xl bg-white/10 border border-white/20 text-white focus:outline-none focus:ring-2 focus:ring-purple-500/50 backdrop-blur-sm cursor-pointer">
                    <option value="low" class="bg-slate-800">Low Priority</option>
                    <option value="medium" selected class="bg-slate-800">Medium Priority</option>
                    <option value="high" class="bg-slate-800">High Priority</option>
                </select>
                <button type="submit" 
                    class="px-8 py-3.5 bg-gradient-to-r from-purple-500 to-cyan-500 text-white rounded-xl font-semibold hover:opacity-90 transition-all hover:scale-105 active:scale-95 shadow-lg shadow-purple-500/25">
                    Add Task
                </button>
            </form>
        </div>

        <!-- Statistics Bar -->
        <div class="flex flex-wrap justify-center gap-3 mb-8" id="stats">
            <div class="px-5 py-2.5 bg-white/5 rounded-xl border border-white/10 backdrop-blur-sm flex items-center gap-2">
                <span class="text-xl">📊</span>
                <span class="text-slate-400">Total:</span>
                <span class="text-white font-bold text-lg" id="totalCount">0</span>
            </div>
            <div class="px-5 py-2.5 bg-white/5 rounded-xl border border-white/10 backdrop-blur-sm flex items-center gap-2">
                <span class="text-xl">⏳</span>
                <span class="text-slate-400">In Progress:</span>
                <span class="text-blue-400 font-bold text-lg" id="progressCount">0</span>
            </div>
            <div class="px-5 py-2.5 bg-white/5 rounded-xl border border-white/10 backdrop-blur-sm flex items-center gap-2">
                <span class="text-xl">✅</span>
                <span class="text-slate-400">Completed:</span>
                <span class="text-emerald-400 font-bold text-lg" id="doneCount">0</span>
            </div>
        </div>

        <!-- Kanban Board - Three Column Layout -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            
            <!-- TODO Column -->
            <div class="column bg-white/5 rounded-2xl p-4 border border-white/10 backdrop-blur-sm transition-all duration-200"
                 ondragover="handleDragOver(event)" 
                 ondrop="handleDrop(event, 'todo')" 
                 ondragleave="handleDragLeave(event)">
                <div class="flex items-center gap-2 mb-4 pb-3 border-b border-white/10">
                    <span class="text-2xl">📋</span>
                    <h2 class="text-lg font-semibold text-white">To Do</h2>
                    <span class="ml-auto px-2.5 py-1 bg-slate-700/50 rounded-full text-xs text-slate-300 font-medium" id="todoCounter">0</span>
                </div>
                <div id="todo" class="space-y-3 max-h-[500px] overflow-y-auto pr-1"></div>
            </div>

            <!-- IN PROGRESS Column -->
            <div class="column bg-white/5 rounded-2xl p-4 border border-white/10 backdrop-blur-sm transition-all duration-200"
                 ondragover="handleDragOver(event)" 
                 ondrop="handleDrop(event, 'progress')" 
                 ondragleave="handleDragLeave(event)">
                <div class="flex items-center gap-2 mb-4 pb-3 border-b border-white/10">
                    <span class="text-2xl">🔄</span>
                    <h2 class="text-lg font-semibold text-white">In Progress</h2>
                    <span class="ml-auto px-2.5 py-1 bg-blue-600/50 rounded-full text-xs text-blue-100 font-medium" id="progressCounter">0</span>
                </div>
                <div id="progress" class="space-y-3 max-h-[500px] overflow-y-auto pr-1"></div>
            </div>

            <!-- DONE Column -->
            <div class="column bg-white/5 rounded-2xl p-4 border border-white/10 backdrop-blur-sm transition-all duration-200"
                 ondragover="handleDragOver(event)" 
                 ondrop="handleDrop(event, 'done')" 
                 ondragleave="handleDragLeave(event)">
                <div class="flex items-center gap-2 mb-4 pb-3 border-b border-white/10">
                    <span class="text-2xl">✅</span>
                    <h2 class="text-lg font-semibold text-white">Completed</h2>
                    <span class="ml-auto px-2.5 py-1 bg-emerald-600/50 rounded-full text-xs text-emerald-100 font-medium" id="doneCounter">0</span>
                </div>
                <div id="done" class="space-y-3 max-h-[500px] overflow-y-auto pr-1"></div>
            </div>
        </div>

        <!-- Footer with Instructions -->
        <footer class="text-center mt-10 space-y-2">
            <p class="text-slate-400 text-sm">
                <span class="px-2 py-1 bg-white/5 rounded-md mx-1">Drag & Drop</span> to move tasks
                <span class="mx-2">•</span>
                <span class="px-2 py-1 bg-white/5 rounded-md mx-1">Double Click</span> to delete
                <span class="mx-2">•</span>
                <span class="px-2 py-1 bg-white/5 rounded-md mx-1">Click Title</span> to edit
            </p>
            <p class="text-slate-500 text-xs">
                Open in multiple browser tabs to see real-time synchronization
            </p>
        </footer>
    </div>

    <!-- Edit Modal -->
    <div id="editModal" class="fixed inset-0 bg-black/50 backdrop-blur-sm hidden items-center justify-center z-50">
        <div class="bg-slate-800 rounded-2xl p-6 w-full max-w-md mx-4 border border-white/10">
            <h3 class="text-xl font-semibold text-white mb-4">Edit Task</h3>
            <input type="hidden" id="editTaskId">
            <div class="space-y-4">
                <div>
                    <label class="block text-sm text-slate-400 mb-1">Title</label>
                    <input type="text" id="editTitle" 
                        class="w-full px-4 py-2.5 rounded-lg bg-white/10 border border-white/20 text-white focus:outline-none focus:ring-2 focus:ring-purple-500/50">
                </div>
                <div>
                    <label class="block text-sm text-slate-400 mb-1">Priority</label>
                    <select id="editPriority" 
                        class="w-full px-4 py-2.5 rounded-lg bg-white/10 border border-white/20 text-white focus:outline-none focus:ring-2 focus:ring-purple-500/50">
                        <option value="low" class="bg-slate-800">Low</option>
                        <option value="medium" class="bg-slate-800">Medium</option>
                        <option value="high" class="bg-slate-800">High</option>
                    </select>
                </div>
            </div>
            <div class="flex gap-3 mt-6">
                <button onclick="closeEditModal()" 
                    class="flex-1 px-4 py-2.5 bg-white/10 text-white rounded-lg hover:bg-white/20 transition-colors">
                    Cancel
                </button>
                <button onclick="saveEdit()" 
                    class="flex-1 px-4 py-2.5 bg-purple-500 text-white rounded-lg hover:bg-purple-600 transition-colors">
                    Save Changes
                </button>
            </div>
        </div>
    </div>

    <script>
        // ====================================================================
        // CONFIGURATION
        // ====================================================================
        
        // Color mappings for task cards
        const colorClasses = {
            emerald: 'from-emerald-500/20 to-emerald-600/20 border-emerald-500/30 hover:border-emerald-400/50',
            blue: 'from-blue-500/20 to-blue-600/20 border-blue-500/30 hover:border-blue-400/50',
            amber: 'from-amber-500/20 to-amber-600/20 border-amber-500/30 hover:border-amber-400/50',
            rose: 'from-rose-500/20 to-rose-600/20 border-rose-500/30 hover:border-rose-400/50',
            violet: 'from-violet-500/20 to-violet-600/20 border-violet-500/30 hover:border-violet-400/50',
            cyan: 'from-cyan-500/20 to-cyan-600/20 border-cyan-500/30 hover:border-cyan-400/50',
            indigo: 'from-indigo-500/20 to-indigo-600/20 border-indigo-500/30 hover:border-indigo-400/50',
            pink: 'from-pink-500/20 to-pink-600/20 border-pink-500/30 hover:border-pink-400/50',
        };

        // Priority labels and icons
        const priorityConfig = {
            high: { label: 'High', icon: '🔴', class: 'priority-high' },
            medium: { label: 'Medium', icon: '🟡', class: 'priority-medium' },
            low: { label: 'Low', icon: '🟢', class: 'priority-low' },
        };

        // State for drag operations
        let draggedId = null;

        // ====================================================================
        // UI RENDERING
        // ====================================================================

        // Creates HTML for a single task card
        function createTaskCard(task) {
            const colors = colorClasses[task.color] || colorClasses.blue;
            const priority = priorityConfig[task.priority] || priorityConfig.medium;
            const createdDate = new Date(task.created_at).toLocaleDateString('en-US', {
                month: 'short', day: 'numeric'
            });
            
            return ` + "`" + `
                <div class="task-card animate-in p-4 rounded-xl bg-gradient-to-br ${colors} border cursor-grab active:cursor-grabbing ${priority.class}"
                     draggable="true" 
                     data-id="${task.id}"
                     ondragstart="handleDragStart(event, '${task.id}')"
                     ondragend="handleDragEnd(event)"
                     ondblclick="deleteTask('${task.id}')">
                    <div class="flex items-start justify-between gap-2">
                        <p class="text-white font-medium flex-1 cursor-pointer hover:text-purple-300 transition-colors" 
                           onclick="openEditModal('${task.id}', '${task.title.replace(/'/g, "\\'")}', '${task.priority}')">${task.title}</p>
                        <span class="text-xs opacity-60">${priority.icon}</span>
                    </div>
                    <div class="flex items-center justify-between mt-3">
                        <span class="text-slate-400 text-xs">${createdDate}</span>
                        <span class="text-xs px-2 py-0.5 rounded-full bg-white/10 text-slate-300">${priority.label}</span>
                    </div>
                </div>
            ` + "`" + `;
        }

        // Renders all tasks into their respective columns
        function renderTasks(tasks) {
            const columns = { todo: [], progress: [], done: [] };
            
            // Sort tasks by creation date (newest first)
            tasks.sort((a, b) => new Date(b.created_at) - new Date(a.created_at));
            
            // Group tasks by status
            tasks.forEach(task => {
                if (columns[task.status]) {
                    columns[task.status].push(task);
                }
            });

            // Update each column's content
            ['todo', 'progress', 'done'].forEach(status => {
                const container = document.getElementById(status);
                container.innerHTML = columns[status].length 
                    ? columns[status].map(createTaskCard).join('')
                    : '<p class="text-center text-slate-500 text-sm py-8">No tasks here</p>';
            });

            // Update counters
            document.getElementById('todoCounter').textContent = columns.todo.length;
            document.getElementById('progressCounter').textContent = columns.progress.length;
            document.getElementById('doneCounter').textContent = columns.done.length;
            document.getElementById('totalCount').textContent = tasks.length;
            document.getElementById('progressCount').textContent = columns.progress.length;
            document.getElementById('doneCount').textContent = columns.done.length;
        }

        // ====================================================================
        // API CALLS
        // ====================================================================

        // Fetches all tasks from the server
        async function loadTasks() {
            try {
                const response = await fetch('/api/tasks');
                const tasks = await response.json();
                renderTasks(tasks || []);
            } catch (error) {
                console.error('Failed to load tasks:', error);
            }
        }

        // Creates a new task
        async function createTask(title, priority) {
            try {
                await fetch('/api/tasks', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ title, priority })
                });
            } catch (error) {
                console.error('Failed to create task:', error);
            }
        }

        // Moves a task to a different column
        async function moveTask(id, status) {
            try {
                await fetch('/api/tasks/move', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ id, status })
                });
            } catch (error) {
                console.error('Failed to move task:', error);
            }
        }

        // Updates task details
        async function updateTask(id, title, priority) {
            try {
                await fetch('/api/tasks/update', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ id, title, priority })
                });
            } catch (error) {
                console.error('Failed to update task:', error);
            }
        }

        // Deletes a task
        async function deleteTask(id) {
            if (confirm('Are you sure you want to delete this task?')) {
                try {
                    await fetch('/api/tasks/delete', {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({ id })
                    });
                } catch (error) {
                    console.error('Failed to delete task:', error);
                }
            }
        }

        // ====================================================================
        // DRAG & DROP HANDLERS
        // ====================================================================

        function handleDragStart(event, id) {
            draggedId = id;
            event.dataTransfer.effectAllowed = 'move';
            event.target.classList.add('dragging');
        }

        function handleDragEnd(event) {
            event.target.classList.remove('dragging');
        }

        function handleDragOver(event) {
            event.preventDefault();
            event.currentTarget.classList.add('drag-over');
        }

        function handleDragLeave(event) {
            event.currentTarget.classList.remove('drag-over');
        }

        async function handleDrop(event, status) {
            event.preventDefault();
            event.currentTarget.classList.remove('drag-over');
            
            if (draggedId) {
                await moveTask(draggedId, status);
                draggedId = null;
            }
        }

        // ====================================================================
        // EDIT MODAL
        // ====================================================================

        function openEditModal(id, title, priority) {
            document.getElementById('editTaskId').value = id;
            document.getElementById('editTitle').value = title;
            document.getElementById('editPriority').value = priority;
            document.getElementById('editModal').classList.remove('hidden');
            document.getElementById('editModal').classList.add('flex');
            document.getElementById('editTitle').focus();
        }

        function closeEditModal() {
            document.getElementById('editModal').classList.add('hidden');
            document.getElementById('editModal').classList.remove('flex');
        }

        async function saveEdit() {
            const id = document.getElementById('editTaskId').value;
            const title = document.getElementById('editTitle').value.trim();
            const priority = document.getElementById('editPriority').value;
            
            if (title) {
                await updateTask(id, title, priority);
                closeEditModal();
            }
        }

        // Close modal on outside click
        document.getElementById('editModal').addEventListener('click', (e) => {
            if (e.target.id === 'editModal') closeEditModal();
        });

        // ====================================================================
        // EVENT LISTENERS
        // ====================================================================

        // Form submission for new tasks
        document.getElementById('taskForm').addEventListener('submit', async (e) => {
            e.preventDefault();
            const titleInput = document.getElementById('taskInput');
            const priorityInput = document.getElementById('priorityInput');
            const title = titleInput.value.trim();

            if (title) {
                await createTask(title, priorityInput.value);
                titleInput.value = '';
                titleInput.focus();
            }
        });

        // Keyboard shortcuts
        document.addEventListener('keydown', (e) => {
            // Escape to close modal
            if (e.key === 'Escape') closeEditModal();
            
            // Ctrl/Cmd + Enter to submit edit
            if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
                if (!document.getElementById('editModal').classList.contains('hidden')) {
                    saveEdit();
                }
            }
        });

        // ====================================================================
        // SSE CONNECTION
        // ====================================================================

        function connectSSE() {
            const eventSource = new EventSource('/events');
            const statusEl = document.getElementById('status');

            eventSource.onopen = () => {
                statusEl.innerHTML = ` + "`" + `
                    <span class="w-2 h-2 bg-emerald-400 rounded-full animate-pulse"></span>
                    <span class="text-sm text-emerald-400">Connected</span>
                ` + "`" + `;
                statusEl.className = 'mt-3 inline-flex items-center gap-2 px-3 py-1 rounded-full bg-emerald-500/20 border border-emerald-500/30';
            };

            eventSource.onmessage = (event) => {
                if (event.data === 'update' || event.data === 'connected') {
                    loadTasks();
                }
            };

            eventSource.onerror = () => {
                statusEl.innerHTML = ` + "`" + `
                    <span class="w-2 h-2 bg-amber-400 rounded-full animate-pulse"></span>
                    <span class="text-sm text-amber-400">Reconnecting...</span>
                ` + "`" + `;
                statusEl.className = 'mt-3 inline-flex items-center gap-2 px-3 py-1 rounded-full bg-amber-500/20 border border-amber-500/30';
                
                eventSource.close();
                setTimeout(connectSSE, 3000);
            };
        }

        // ====================================================================
        // INITIALIZATION
        // ====================================================================

        loadTasks();
        connectSSE();

        console.log('🚀 Task Board initialized');
        console.log('📡 SSE connection established');
    </script>
</body>
</html>
`))
