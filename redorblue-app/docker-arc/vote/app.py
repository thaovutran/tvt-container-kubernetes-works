from flask import Flask, render_template, request, make_response, g, send_from_directory
import redis
import os
import socket
import random
import json
import logging
import sys


option_a = os.getenv('OPTION_A', "Blue")
option_b = os.getenv('OPTION_B', "Red")
hostname = socket.gethostname()

app = Flask(__name__)

app.logger.setLevel(logging.INFO)

redis_client = redis.from_url(os.getenv('REDIS_URL', 'redis://redis:6379/0'))

@app.route("/", methods=['POST','GET'])
def index():
    voter_id = request.cookies.get('voter_id')
    if not voter_id:
        voter_id = hex(random.getrandbits(64))[2:-1]

    vote = None

    if request.method == 'POST':
        vote = request.form['vote']
        app.logger.info('Received vote for %s', vote)
        data = json.dumps({'voter_id': voter_id, 'vote': vote})
        redis_client.rpush('votes', data)

    resp = make_response(render_template(
        'index.html',
        option_a=option_a,
        option_b=option_b,
        hostname=hostname,
        vote=vote,
    ))
    resp.set_cookie('voter_id', voter_id)
    return resp


if __name__ == "__main__":
    app.run(host='0.0.0.0', port=8080, debug=True, threaded=True)

