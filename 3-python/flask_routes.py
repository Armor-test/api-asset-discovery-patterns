"""
Flask API Routes - Customers Domain
Demonstrates all Flask route patterns supported by API Asset Discovery
"""

from flask import Flask, jsonify, request

app = Flask(__name__)

# Pattern 1: @app.get() decorator
@app.get('/customers')
def get_customers():
    """List all customers"""
    return jsonify([])

# Pattern 2: @app.post() decorator
@app.post('/customers')
def create_customer():
    """Create a new customer"""
    return jsonify({}), 201

# Pattern 3: @app.route() with explicit method
@app.route('/customers/<int:id>', methods=['GET'])
def get_customer(id):
    """Get customer by ID - parameter normalization test"""
    return jsonify({})

# Pattern 4: @app.put() decorator
@app.put('/customers/<int:id>')
def update_customer(id):
    """Update customer"""
    return jsonify({})

# Pattern 5: @app.delete() decorator
@app.delete('/customers/<int:id>')
def delete_customer(id):
    """Delete customer"""
    return '', 204

# Pattern 6: Path with multiple parameters
@app.get('/customers/<int:customer_id>/orders/<int:order_id>')
def get_customer_order(customer_id, order_id):
    """Test multiple parameters in path"""
    return jsonify({})

if __name__ == '__main__':
    app.run(debug=True)
