# Decoder

## Описание
> Приложение представляет собой простую утилиту для работы с Base64 форматом. 

> Позволяет как зашифровать, так и расшифровать данные Base64 

![alt text](img/image.png)

## Как запустить?

Для начала, необходимо заполнить файл `local.yaml` (См. папку config/, лежит пример файла конфигурации, local.yaml.example)

Необходимо просто указать адрес запускаемого сервера:
```
env: local

http:
  address: "0.0.0.0:9876"
```

Далее, запускается командой:

```bash
# можно передать переменную окружения любым другим известным способом
CONFIG_PATH=/home/sh0rtener/files/sources/testplace/golang-tutor/practice/decoder/config/local.yaml go run src/main.go
```