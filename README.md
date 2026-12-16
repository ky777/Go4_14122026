# Go4_31032025

##Установка MongoDB Community Server
https://www.mongodb.com/docs/manual/administration/install-community-linux/?linux-method=pkg&linux-distro=ubuntu
```bash
sudo apt-get install gnupg curl

curl -fsSL https://pgp.mongodb.com/server-9.asc | \
   sudo gpg -o /usr/share/keyrings/mongodb-server-9.gpg \
   --dearmor

echo "deb [ arch=amd64,arm64 signed-by=/usr/share/keyrings/mongodb-server-9.gpg ] https://repo.mongodb.org/apt/ubuntu noble/mongodb-org/9.0 multiverse" | sudo tee /etc/apt/sources.list.d/mongodb-org-9.0.list

sudo apt-get update

sudo apt-get install -y mongodb-org

mongod --version
```
Проверка статуса: 
```bash
sudo systemctl status mongod
```
Запуск: 
```bash
sudo systemctl start mongod
```
Автозапуск при старте системы: 
```bash
sudo systemctl enable mongod
```

## MongoDB Compass на Ubuntu в России 

```bash
sudo apt update
sudo apt install -y wget

wget https://downloads.mongodb.com/compass/mongodb-compass_1.53.4_amd64.deb

sudo apt install -y ./mongodb-compass_1.53.4_amd64.deb

mongodb-compass --version
mongodb-compass
```
Переключение базы данных:
```bash
use admin
```
#### Инструмент: Mongotui



