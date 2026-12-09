package tcpserver

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	mythicConfig "github.com/middleman1337/mystro-container/config"
	"github.com/middleman1337/mystro-container/logging"
)

const (
	// dialTimeout is the time the service waits for the peer to answer.
	dialTimeout = 10 * time.Second
	// pollInterval is the time between two questions for tasking.
	pollInterval = 5 * time.Second
	// retryDelay is the time the service waits before it dials again.
	retryDelay = 5 * time.Second
	// uuidLength is the length of the identifier every message carries.
	uuidLength = 36
)

// Peer is one agent the service dials.
type Peer struct {
	manager *PeerManager
	target  TargetConfig
	mutex   sync.Mutex
	uuid    string
	linked  bool
}

// PeerManager holds the peers of the profile and carries their messages.
type PeerManager struct {
	instance InstanceConfig
	mutex    sync.Mutex
	peers    map[string]*Peer
	client   *http.Client
}

// Initialize prepares the manager of the peers.
func Initialize(configInstance InstanceConfig) *PeerManager {
	manager := &PeerManager{
		instance: configInstance,
		peers:    make(map[string]*Peer),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
	for _, target := range configInstance.Targets {
		manager.peers[target.Name] = &Peer{manager: manager, target: target}
	}
	return manager
}

// Start dials every peer of the manager and keeps the links up.
func (m *PeerManager) Start(ctx context.Context) {
	m.mutex.Lock()
	for _, peer := range m.peers {
		go peer.run(ctx)
	}
	m.mutex.Unlock()
}

// Peers returns the peers of the manager with their state.
func (m *PeerManager) Peers() []map[string]interface{} {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	rows := []map[string]interface{}{}
	for name, peer := range m.peers {
		rows = append(rows, peer.state(name))
	}
	return rows
}

// AddPeer adds a peer to the manager and dials it.
func (m *PeerManager) AddPeer(ctx context.Context, target TargetConfig) error {
	if target.Host == "" {
		return fmt.Errorf("the peer names no host")
	}
	if target.Port < 1 || target.Port > 65535 {
		return fmt.Errorf("the port of the peer is %d, a port of the tcp range is expected", target.Port)
	}
	if target.Name == "" {
		target.Name = fmt.Sprintf("%s:%d", target.Host, target.Port)
	}
	m.mutex.Lock()
	peer, exists := m.peers[target.Name]
	if !exists {
		peer = &Peer{manager: m, target: target}
		m.peers[target.Name] = peer
	}
	m.mutex.Unlock()
	for index := range Config.Instances {
		if Config.Instances[index].Port == m.instance.Port {
			Config.Instances[index].Targets = append(Config.Instances[index].Targets, target)
		}
	}
	if err := WriteLocalConfig(); err != nil {
		return err
	}
	if !exists {
		go peer.run(ctx)
	}
	return nil
}

// RemovePeer takes a peer out of the manager.
func (m *PeerManager) RemovePeer(name string) error {
	m.mutex.Lock()
	_, exists := m.peers[name]
	delete(m.peers, name)
	m.mutex.Unlock()
	if !exists {
		return fmt.Errorf("the peer %s is not known", name)
	}
	for index := range Config.Instances {
		if Config.Instances[index].Port == m.instance.Port {
			kept := []TargetConfig{}
			for _, target := range Config.Instances[index].Targets {
				if target.Name != name {
					kept = append(kept, target)
				}
			}
			Config.Instances[index].Targets = kept
		}
	}
	return WriteLocalConfig()
}

// state reports the state of the peer.
func (p *Peer) state(name string) map[string]interface{} {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return map[string]interface{}{
		"name":    name,
		"host":    p.target.Host,
		"port":    p.target.Port,
		"linked":  p.linked,
		"uuid":    p.uuid,
	}
}

// run dials the peer and keeps the link up.
func (p *Peer) run(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		err := p.link(ctx)
		if err != nil && ctx.Err() == nil {
			logging.LogError(err, "the link to the peer is down", "peer", p.target.Name)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(retryDelay):
		}
	}
}

// link dials the peer and carries the messages until the link breaks.
func (p *Peer) link(ctx context.Context) error {
	address := net.JoinHostPort(p.target.Host, strconv.Itoa(p.target.Port))
	conn, err := net.DialTimeout("tcp", address, dialTimeout)
	if err != nil {
		return err
	}
	defer conn.Close()
	p.mutex.Lock()
	p.linked = true
	p.mutex.Unlock()
	logging.LogInfo("linked the peer", "peer", p.target.Name, "address", address)
	failed := make(chan error, 1)
	go func() {
		failed <- p.readLoop(conn)
	}()
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-failed:
			p.mutex.Lock()
			p.linked = false
			p.mutex.Unlock()
			return err
		case <-ticker.C:
			p.poll(conn)
		}
	}
}

// readLoop takes the messages of the peer and hands them to the team server.
func (p *Peer) readLoop(conn net.Conn) error {
	for {
		message, err := ReadMessage(conn)
		if err != nil {
			return err
		}
		if len(message) == 0 {
			continue
		}
		p.rememberUUID(message)
		response, err := p.manager.sendToMythic(message)
		if err != nil {
			logging.LogError(err, "the team server took the message of the peer badly", "peer", p.target.Name)
			continue
		}
		if len(response) == 0 {
			continue
		}
		p.mutex.Lock()
		err = WriteMessage(conn, response)
		p.mutex.Unlock()
		if err != nil {
			return err
		}
	}
}

// rememberUUID keeps the identifier the messages of the peer carry.
func (p *Peer) rememberUUID(message []byte) {
	decoded, err := base64.StdEncoding.DecodeString(string(message))
	if err != nil {
		return
	}
	if len(decoded) < uuidLength {
		return
	}
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.uuid == "" {
		p.uuid = string(decoded[:uuidLength])
	}
}

// poll asks the team server for the tasking of the peer.
func (p *Peer) poll(conn net.Conn) {
	p.mutex.Lock()
	uuid := p.uuid
	p.mutex.Unlock()
	if uuid == "" {
		return
	}
	poll, err := json.Marshal(map[string]interface{}{"action": "get_tasking", "tasking_size": -1})
	if err != nil {
		return
	}
	message := base64.StdEncoding.EncodeToString(append([]byte(uuid), poll...))
	response, err := p.manager.sendToMythic([]byte(message))
	if err != nil {
		logging.LogError(err, "the team server took the question for tasking badly", "peer", p.target.Name)
		return
	}
	if len(response) == 0 {
		return
	}
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if err = WriteMessage(conn, response); err != nil {
		logging.LogError(err, "the peer took the tasking badly", "peer", p.target.Name)
	}
}

// sendToMythic hands a message of the peer to the team server and returns the
// answer of the team server.
func (m *PeerManager) sendToMythic(message []byte) ([]byte, error) {
	requestURL := fmt.Sprintf("http://%s:%d/agent_message", mythicConfig.MythicConfig.MythicServerHost, mythicConfig.MythicConfig.MythicServerPort)
	request, err := http.NewRequest("POST", requestURL, bytes.NewBuffer(message))
	if err != nil {
		return nil, err
	}
	request.Header.Set("mythic", "tcp")
	response, err := m.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the team server answered %d", response.StatusCode)
	}
	return body, nil
}
