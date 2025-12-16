day=$1
name="d$1"

cp -r template $name
mv $name/dd.go $name/${day}.go
mv $name/dd_test.go $name/${day}_test.go
sed -i '' "s/dxx/$name/g" $name/${day}.go
sed -i '' "s/dxx/$name/g" $name/${day}_test.go
