a simple lazy ttl cache in go.

each time has a last used time. 
when the last used time is greater than ttl, the item is considered expired and a new value is generated on the next access.

