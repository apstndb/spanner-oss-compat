CREATE TABLE Items (
  ParentId STRING(36) NOT NULL,
  ItemId   STRING(36) NOT NULL,
) PRIMARY KEY (ParentId, ItemId);

CREATE INDEX ItemsByItemId ON Items (ItemId);
