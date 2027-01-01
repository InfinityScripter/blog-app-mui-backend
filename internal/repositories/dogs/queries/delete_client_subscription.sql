DELETE FROM dogs_push_subscriptions
WHERE endpoint = @endpoint
  AND client_id = (SELECT id FROM dogs_clients WHERE access_token = @access_token)
