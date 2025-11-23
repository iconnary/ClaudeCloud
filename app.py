import os
from flask import Flask, jsonify, request

app = Flask(__name__)

@app.route('/')
def hello():
    """Simple hello endpoint"""
    return jsonify({
        'message': 'Hello from Cloud Run!',
        'status': 'success',
        'service': 'ClaudeCloud'
    })

@app.route('/health')
def health():
    """Health check endpoint for Cloud Run"""
    return jsonify({
        'status': 'healthy',
        'service': 'ClaudeCloud'
    }), 200

@app.route('/echo', methods=['POST'])
def echo():
    """Echo endpoint that returns the posted data"""
    data = request.get_json()
    return jsonify({
        'received': data,
        'message': 'Data echoed successfully'
    })

if __name__ == '__main__':
    # Cloud Run sets the PORT environment variable
    port = int(os.environ.get('PORT', 8080))
    app.run(host='0.0.0.0', port=port, debug=False)
