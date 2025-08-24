### Seeding Database
```sh
docker compose up db
docker exec -it <id of db> cqlsh
SOURCE '/app/db/scripts/db.csql';
```

### Flow Chart