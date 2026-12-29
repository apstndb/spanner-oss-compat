CREATE TABLE Items (
  ParentId STRING(36) NOT NULL,
  ItemId   STRING(36) NOT NULL,
) PRIMARY KEY (ParentId);

CREATE INDEX ItemsByItemId ON Items (ItemId);
