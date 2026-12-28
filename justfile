run year="2015" day="1" part="1":
  go run main.go --year {{year}} --day {{day}} --part {{part}}

add year="2015" day="1":
  #!/usr/bin/env bash
  printf -v paddedDay "%02d" "{{day}}"
  DIR="./{{year}}/day${paddedDay}"
  if [ -d "$DIR" ] && [ -n "$(ls -A -- "$DIR" 2>/dev/null)" ]; then
    echo "$DIR exists and is not empty."
  else
    echo "Creating $DIR now"
    mkdir -p $DIR
    cp -r ./templates/* $DIR
    mv $DIR/main.go.tpl $DIR/main.go
  fi
