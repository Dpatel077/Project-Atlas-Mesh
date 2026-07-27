import pika
import json
import time
import logging

# Set up a structured logger that writes to a file
logging.basicConfig(filename='metrics.log', level=logging.INFO, format='%(message)s')

def process_task(ch, method, properties, body):
    start_time = time.time() # Start the stopwatch
    
    data = json.loads(body)
    task_id = data.get("id")
    task_prompt = data.get("prompt")
    
    print(f"Python Agent: Processing Task {task_id}...")
    time.sleep(2) # Simulate work
    
    # Calculate exact latency in milliseconds
    latency_ms = round((time.time() - start_time) * 1000, 2)
    
    # Create a structured log entry
    log_entry = {
        "event": "task_completed",
        "task_id": task_id,
        "latency_ms": latency_ms,
        "status": "success"
    }
    
    # Write the JSON log to our metrics.log file
    logging.info(json.dumps(log_entry))
    print(f"Python Agent: Task {task_id} completed in {latency_ms}ms")
    
    ch.basic_ack(delivery_tag=method.delivery_tag)

connection = pika.BlockingConnection(pika.ConnectionParameters('localhost'))
channel = connection.channel()
channel.queue_declare(queue='task_queue', durable=True)
channel.basic_qos(prefetch_count=1)
channel.basic_consume(queue='task_queue', on_message_callback=process_task)

print('Python Agent: Waiting for tasks. Press CTRL+C to exit.')
try:
    channel.start_consuming()
except KeyboardInterrupt:
    print('\nShutting down gracefully...')
    channel.stop_consuming()
    connection.close()