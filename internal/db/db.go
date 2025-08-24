package db

import (
	"errors"
	"fmt"
	"time"

	"github.com/gocql/gocql"
	"github.com/scylladb/gocqlx/v2"
	"techytechster.com/gamesauthnauthz/pkg/idb"
)

var keyspaceName = "techytechstergamesauthkeyspace"

type db struct {
	dbSession *gocqlx.Session
}

func (d *db) Close() {
	d.dbSession.Close()
}

func newCluster(useKeyspace bool) *gocql.ClusterConfig {
	retryPolicy := &gocql.ExponentialBackoffRetryPolicy{
		Min:        time.Second,
		Max:        10 * time.Second,
		NumRetries: 5,
	}
	// list every host in newcluster call
	cluster := gocql.NewCluster("db")
	if useKeyspace {
		cluster.Keyspace = keyspaceName
	}
	cluster.Timeout = 5 * time.Second
	cluster.RetryPolicy = retryPolicy
	cluster.Consistency = gocql.Quorum
	cluster.PoolConfig.HostSelectionPolicy = gocql.TokenAwareHostPolicy(gocql.RoundRobinHostPolicy())
	return cluster
}

var errFailedToCreateDBSession = fmt.Errorf("failed to create ScyllaDB session")

func New() (idb.IDB, error) {
	session, err := gocqlx.WrapSession(gocql.NewSession(*newCluster(false)))
	if err != nil {
		return nil, errors.Join(errFailedToCreateDBSession, err)
	}
	err = session.Query(fmt.Sprintf("CREATE KEYSPACE IF NOT EXISTS %s WITH replication = {'class': 'NetworkTopologyStrategy', 'replication_factor' : 3} AND tablets = {'enabled': 'false'}", keyspaceName), nil).ExecRelease()
	if err != nil {
		return nil, errors.Join(errFailedToCreateDBSession, err)
	}
	session.Close()
	session, err = gocqlx.WrapSession(gocql.NewSession(*newCluster(true)))
	if err != nil {
		return nil, errors.Join(errFailedToCreateDBSession, err)
	}
	return &db{
		dbSession: &session,
	}, nil
}
