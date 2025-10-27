package config_man

import (
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// AuthMethod is a typed enum for how we authenticate to a host.
type AuthMethod string

const (
	AuthPassword AuthMethod = "password"
	AuthKey      AuthMethod = "key"
	AuthAgent    AuthMethod = "agent"
)

// Server is the strongly-typed, normalized model we will use everywhere.
type Server struct {
	Name     string            `yaml:"name"`
	Host     string            `yaml:"host"`
	Port     int               `yaml:"port"`
	User     string            `yaml:"user"`
	Method   AuthMethod        `yaml:"auth_method"`
	Password string            `yaml:"password,omitempty"`
	KeyPath  string            `yaml:"key_path,omitempty"`
	Labels   map[string]string `yaml:"labels,omitempty"`
}

// Address returns host:port for convenience.
func (s Server) Address() string { return fmt.Sprintf("%s:%d", s.Host, s.Port) }

// ---- Flexible layer (only used for parsing YAML) ----
// Using pointers lets us check if a field was absent vs empty.
type serverFlex struct {
	Name       *string           `yaml:"name"`
	Host       *string           `yaml:"host"`
	Port       *int              `yaml:"port"`
	User       *string           `yaml:"user"`
	AuthMethod *string           `yaml:"auth_method"`
	Password   *string           `yaml:"password"`
	KeyPath    *string           `yaml:"key_path"`
	Labels     map[string]string `yaml:"labels"`
}

type fileModel struct {
	Servers []serverFlex `yaml:"servers"`
}

// Load reads YAML from path and returns a normalized Config.
func Load(path string) ([]Server, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var fm fileModel
	if err := yaml.Unmarshal(data, &fm); err != nil {
		return nil, err
	}
	servers := make([]Server, 0, len(fm.Servers))
	var errs error
	for i, fx := range fm.Servers {
		s, err := toServer(i, fx)
		if err != nil {
			// accumulate all errors so the user can fix them in one go
			if errs == nil {
				errs = fmt.Errorf("config errors: ")
			}
			errs = fmt.Errorf("%w\n  - server[%d]: %v", errs, i, err)
			continue
		}
		servers = append(servers, s)
	}
	if errs != nil {
		return nil, errs
	}
	return servers, nil
}

func toServer(idx int, fx serverFlex) (Server, error) {
	// basic presence validation
	missing := func(name string) error { return fmt.Errorf("missing required field %q", name) }
	if fx.Name == nil || *fx.Name == "" {
		return Server{}, missing("name")
	}
	if fx.Host == nil || *fx.Host == "" {
		return Server{}, missing("host")
	}
	if fx.Port == nil || *fx.Port == 0 {
		return Server{}, missing("port")
	}
	if fx.User == nil || *fx.User == "" {
		return Server{}, missing("user")
	}
	if fx.AuthMethod == nil || *fx.AuthMethod == "" {
		return Server{}, missing("auth_method")
	}

	// normalize method
	var method AuthMethod
	switch *fx.AuthMethod {
	case string(AuthPassword):
		method = AuthPassword
		if fx.Password == nil || *fx.Password == "" {
			return Server{}, errors.New("auth_method 'password' requires 'password'")
		}
	case string(AuthKey):
		method = AuthKey
		if fx.KeyPath == nil || *fx.KeyPath == "" {
			return Server{}, errors.New("auth_method 'key' requires 'key_path'")
		}
	case string(AuthAgent):
		method = AuthAgent
	default:
		return Server{}, fmt.Errorf("unsupported auth_method %q (allowed: password|key|agent)", *fx.AuthMethod)
	}

	// build the typed model
	s := Server{
		Name:   *fx.Name,
		Host:   *fx.Host,
		Port:   *fx.Port,
		User:   *fx.User,
		Method: method,
		Labels: map[string]string{},
	}
	if fx.Password != nil {
		s.Password = *fx.Password
	}
	if fx.KeyPath != nil {
		s.KeyPath = *fx.KeyPath
	}
	if fx.Labels != nil {
		s.Labels = fx.Labels
	}
	return s, nil
}
