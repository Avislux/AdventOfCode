from pathlib import Path
import re
file_path = 'inputs/day2.txt'
contents = Path(file_path).read_text()
# contents = "vbgyor"
route = "roygbv"
optimalRoute = "rvbgyo"
chars = list(contents)
chars.sort(key=lambda x: optimalRoute.index(x)) # 6227 too low
#6241
position = 0
for char in chars:
    routeIndex = route.index(char)

    currentCharacterIndex = position % len(route)
    distance =  routeIndex - currentCharacterIndex
    if distance == 0:
        distance = 6
    if distance < 0:
        distance = 6 + distance
    print (char,distance)
    position+= distance
    pass
print(position)