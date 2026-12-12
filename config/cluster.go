package config

import (
	"errors"
	"net"
	"net/url"
	"strconv"
)

// ClusterConfig describes a database cluster whose members are looked up
// while the collector runs, instead of being listed in the configuration.
type ClusterConfig struct {
	SectionName string
	SystemType  string

	// Settings shared by all members. The system identity fields only hold
	// values set by the user, since each member gets its own identity.
	Template ServerConfig
}

// ClusterMember is one database server that is part of a cluster.
type ClusterMember struct {
	// The provider's name for the member, unique within the cluster
	ID     string
	Host   string
	Port   int
	Writer bool
	// Set when the cluster lists the member, but its details could not be
	// looked up. Host and Port are not set in that case.
	LookupError error
}

func makeClusterConfig(template ServerConfig) (ClusterConfig, error) {
	if template.AwsDbClusterID == "" {
		return ClusterConfig{}, errors.New("discover_cluster_members requires aws_db_cluster_id, or db_host set to an Amazon Aurora cluster endpoint")
	}
	if template.AwsDbInstanceID != "" {
		return ClusterConfig{}, errors.New("discover_cluster_members can't be combined with aws_db_instance_id, or with db_host set to an instance endpoint")
	}
	if template.SystemID != "" {
		return ClusterConfig{}, errors.New("discover_cluster_members can't be combined with api_system_id, since all cluster members would be reported as the same server")
	}

	_, systemType, _, _, _, _ := identifySystem(template)
	return ClusterConfig{SectionName: template.SectionName, SystemType: systemType, Template: template}, nil
}

// MemberConfig returns the configuration for monitoring the given member. It
// has the same identity as a server section that names the member directly.
func (c ClusterConfig) MemberConfig(member ClusterMember) ServerConfig {
	config := c.Template
	config.DiscoverClusterMembers = false
	if c.SectionName == "" {
		config.SectionName = member.ID
	} else {
		config.SectionName = c.SectionName + "/" + member.ID
	}
	config.setDbHostAndPort(member.Host, member.Port)
	config.AwsDbInstanceID = member.ID
	applyHostDefaults(&config)

	config.SystemID, config.SystemType, config.SystemScope, config.SystemIDFallback, config.SystemTypeFallback, config.SystemScopeFallback = identifySystem(config)
	config.Identifier = ServerIdentifier{
		APIKey:      config.APIKey,
		APIBaseURL:  config.APIBaseURL,
		SystemID:    config.SystemID,
		SystemType:  config.SystemType,
		SystemScope: config.SystemScope,
	}
	return config
}

// A port of zero keeps the configured port.
func (config *ServerConfig) setDbHostAndPort(host string, port int) {
	if config.DbURL == "" {
		config.DbHost = host
		if port != 0 {
			config.DbPort = port
		}
		return
	}

	u, err := url.Parse(config.DbURL)
	if err != nil {
		// Matches the accessors for the other connection settings, which treat
		// an unparsable URL as having no value
		return
	}
	if port == 0 {
		port = config.GetDbPort()
	}
	u.Host = net.JoinHostPort(host, strconv.Itoa(port))
	config.DbURL = u.String()
}

// ClusterTemplates returns the settings shared by the members of each cluster.
func (c Config) ClusterTemplates() []ServerConfig {
	templates := make([]ServerConfig, 0, len(c.Clusters))
	for _, cluster := range c.Clusters {
		templates = append(templates, cluster.Template)
	}
	return templates
}
