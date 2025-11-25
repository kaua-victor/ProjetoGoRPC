package remotelist

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type RemoteList struct {
	mu    sync.Mutex
	lists map[string][]int
}

type AppendArgs struct {
	ListID string
	Value  int
}

type GetArgs struct {
	ListID string
	Index  int
}

type RemoveArgs struct {
	ListID string
}

type SizeArgs struct {
	ListID string
}

func (l *RemoteList) Append(args AppendArgs, reply *bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	listID := strings.ToLower(args.ListID)

	if _, ok := l.lists[listID]; !ok {
		l.lists[listID] = []int{}
	}

	l.lists[listID] = append(l.lists[listID], args.Value)

	logOperation("append", listID, args.Value)

	fmt.Printf("[APPEND] %s → %d | Estado: %v\n",
		listID, args.Value, l.lists[listID])

	*reply = true
	return nil
}

func (l *RemoteList) Remove(args RemoveArgs, reply *int) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	listID := strings.ToLower(args.ListID)

	list, ok := l.lists[listID]
	if !ok {
		return errors.New("lista não existe")
	}

	if len(list) == 0 {
		return errors.New("lista vazia")
	}

	*reply = list[len(list)-1]
	l.lists[args.ListID] = list[:len(list)-1]

	logOperation("remove", args.ListID, *reply)

	fmt.Printf("[REMOVE] %s → %d | Estado: %v\n",
		args.ListID, *reply, l.lists[args.ListID])

	return nil
}

func (l *RemoteList) Get(args GetArgs, reply *int) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	listID := strings.ToLower(args.ListID)

	list, ok := l.lists[listID]
	if !ok {
		return errors.New("lista não existe")
	}

	if args.Index < 0 || args.Index >= len(list) {
		return errors.New("índice fora do limite")
	}

	*reply = list[args.Index]
	return nil
}

func (l *RemoteList) Size(args SizeArgs, reply *int) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	listID := strings.ToLower(args.ListID)

	list, ok := l.lists[listID]
	if !ok {
		return errors.New("lista não existe")
	}

	*reply = len(list)
	return nil
}

func NewRemoteList() *RemoteList {
	lists, logApplied, err := loadState()
	if err != nil || lists == nil {
		lists = make(map[string][]int)
	}

	rl := &RemoteList{lists: lists}

	if logApplied {
		fmt.Println("Logs restantes aplicados. Criando Snapshot inicial e limpando logs.")
		err = saveSnapshot(rl.lists)
		if err == nil {
			os.WriteFile(logFile, []byte{}, 0644)
		} else {
			fmt.Println("Erro ao criar snapshot na inicialização:", err)
		}
	}

	go rl.backgroundSnapshotter()

	return rl
}

func (r *RemoteList) backgroundSnapshotter() {
	for {
		time.Sleep(10 * time.Second)

		r.mu.Lock()
		copyLists := make(map[string][]int)
		for id, arr := range r.lists {
			tmp := make([]int, len(arr))
			copy(tmp, arr)
			copyLists[id] = tmp
		}
		r.mu.Unlock()

		err := saveSnapshot(copyLists)

		if err == nil {
			r.mu.Lock()
			os.WriteFile(logFile, []byte{}, 0644)
			r.mu.Unlock()

		} else {
			fmt.Println("Erro ao criar snapshot:", err)
		}
	}
}

const logFile = "operations.log"
const snapshotFile = "snapshot.json"

func logOperation(op string, listID string, value int) {
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Erro ao abrir log:", err)
		return
	}
	defer f.Close()

	line := fmt.Sprintf("%s %s %d\n", op, listID, value)
	f.WriteString(line)
}

func saveSnapshot(lists map[string][]int) error {
	data, err := json.MarshalIndent(lists, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(snapshotFile, data, 0644)
}

func loadSnapshot() (map[string][]int, error) {
	if _, err := os.Stat(snapshotFile); os.IsNotExist(err) {
		return make(map[string][]int), nil
	}

	data, err := os.ReadFile(snapshotFile)
	if err != nil {
		return nil, err
	}

	var lists map[string][]int
	err = json.Unmarshal(data, &lists)
	if err != nil {
		return nil, err
	}

	return lists, nil
}

func loadState() (map[string][]int, bool, error) {
	logApplied := false
	lists, _ := loadSnapshot()

	data, err := os.ReadFile(logFile)
	if os.IsNotExist(err) || len(data) == 0 {
		return lists, logApplied, nil
	}

	if err != nil {
		return lists, logApplied, err
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) > 1 {
		logApplied = true
	}

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		parts := strings.Split(line, " ")
		if len(parts) < 3 {
			continue
		}

		op := parts[0]
		listID := parts[1]
		value, _ := strconv.Atoi(parts[2])

		if _, ok := lists[listID]; !ok {
			lists[listID] = []int{}
		}

		switch op {
		case "append":
			lists[listID] = append(lists[listID], value)
		case "remove":
			if len(lists[listID]) > 0 {
				lists[listID] = lists[listID][:len(lists[listID])-1]
			}

		}
	}

	return lists, logApplied, nil
}
