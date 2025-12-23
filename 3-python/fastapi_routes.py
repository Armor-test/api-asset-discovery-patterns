"""
FastAPI Routes - Inventory Domain
Demonstrates all FastAPI route patterns supported by API Asset Discovery
"""

from fastapi import FastAPI
from typing import Optional

app = FastAPI()

# Pattern 1: @app.get() with path parameter
@app.get("/inventory/items")
async def list_items():
    """List all inventory items"""
    return []

# Pattern 2: @app.post() decorator
@app.post("/inventory/items")
async def create_item():
    """Create inventory item"""
    return {}

# Pattern 3: Path parameter with type hint
@app.get("/inventory/items/{item_id}")
async def get_item(item_id: int):
    """Get item by ID - parameter normalization test"""
    return {}

# Pattern 4: @app.put() decorator
@app.put("/inventory/items/{item_id}")
async def update_item(item_id: int):
    """Update inventory item"""
    return {}

# Pattern 5: @app.delete() decorator
@app.delete("/inventory/items/{item_id}")
async def delete_item(item_id: int):
    """Delete inventory item"""
    return {"status": "deleted"}

# Pattern 6: @app.patch() decorator
@app.patch("/inventory/items/{item_id}")
async def patch_item(item_id: int):
    """Partially update item"""
    return {}

# Pattern 7: Query parameters (path extraction only)
@app.get("/inventory/search")
async def search_items(q: Optional[str] = None):
    """Search items - query params don't affect path extraction"""
    return []

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)
