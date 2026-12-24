package fortune

import (
	"sync"

	"github.com/FlanChanXwO/alonabot-plugin-setu/internal/store"
)

// locker 让同一用户的查看、刷新和偏好修改依次执行，并让群和全局刷新与它们互斥。
// 否则正在取图的查看可能把刚被刷新清除的结果重新写回。
type locker struct {
	scope sync.RWMutex
	// mu 保护 users。
	mu    sync.Mutex
	users map[store.UserKey]*userLock
}

type userLock struct {
	sync.Mutex
	references int
}

// user 锁定一位用户，返回解锁函数；没有等待者时移除该用户的锁。
func (l *locker) user(key store.UserKey) func() {
	l.scope.RLock()
	l.mu.Lock()
	entry := l.users[key]
	if entry == nil {
		entry = &userLock{}
		l.users[key] = entry
	}
	entry.references++
	l.mu.Unlock()
	entry.Lock()

	return func() {
		entry.Unlock()
		l.mu.Lock()
		entry.references--
		if entry.references == 0 {
			delete(l.users, key)
		}
		l.mu.Unlock()
		l.scope.RUnlock()
	}
}

// all 锁定全部用户，返回解锁函数。
func (l *locker) all() func() {
	l.scope.Lock()
	return l.scope.Unlock
}
