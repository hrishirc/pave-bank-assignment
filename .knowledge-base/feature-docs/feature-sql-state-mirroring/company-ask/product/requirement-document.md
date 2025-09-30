While Temporal is the first-class store of state, I'd prefer a SQL database to also mirror the state as backup and also to serve as the point of access for GET calls.

This helps save costs as well as serve as point of reference post workflow closure

## Technical Specifications
- Use an in-memory DB as this is for an interview demo and not exactly a long term project
- We can keep thinking simple by using native queries
- Sync should be immediate and inside the workflow signals/updates
- Keep it normalized except where performance matters (in this I don't see any such special use-case)
- No migration necessary
