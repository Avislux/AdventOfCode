from pathlib import Path
file_path = 'inputs/day4.txt'
contents = Path(file_path).read_text()

lines = contents.split('\n')
totalLines = len(lines)
part = True
upperBound = 9
if part:
    longAssString = "".join(lines)
    lines= [longAssString]
    upperBound = len(longAssString)

print("Total Lines: ", totalLines)
print(lines)
# lines.sort(key=lambda x: len(x))
totalInstructions = 0
for i,line in enumerate(lines):
    chunksMatch = False
    lineRecorded = False
    # if len(line) > 3:
    #     print("on line ",i, line )
    chars = list(line)
    if len(set(chars)) == 1: #if all characters in the string are the same
        totalInstructions +=1
        print(i, line, " quick skip 1")
        totalLines = totalLines - 1
        continue
    if len(set(chars)) == 2 and "?" in chars:  # if all characters in the string are the same
        totalInstructions += 1
        print(i, line, " quick skip 2")
        totalLines = totalLines - 1
        continue
    for chunk_size in range(1, upperBound):
        print("size",chunk_size)
        if chunk_size == len(line):
            # print("line size reached", line, chunk_size)
            totalInstructions += chunk_size
            totalLines = totalLines - 1
            break
        chunks = [line[i:i + chunk_size] for i in range(0, len(line), chunk_size)]
        print(chunks)
        charsAtIndexMatch = None
        for x, character_checking in  enumerate(list(chunks[0])): #take the current char and compare it with that position in each chunk
            # print(line, chunk_size, chunks,x)
            charsAtIndex = [character_checking]
            # if line == "b?":
            #     print(x, character_checking)
            charInIndexMatch = True
            for chunk_being_checked in chunks:
                # if line == "b?":
                #     print(chunk_being_checked)
                chunkCharacters = list(chunk_being_checked)
                if len(chunkCharacters) - 1 >= x:
                    charsAtIndex.append(list(chunk_being_checked)[x])
            uniqueChars = (set(charsAtIndex))
            # print(uniqueChars)
            charsAtIndexMatch = len(uniqueChars) == 1 or (len(uniqueChars) == 2 and "?" in uniqueChars)
            if not charsAtIndexMatch:
                # print(uniqueChars, "wrong at index " , x)
                break

            #keep checking
            # print("found match for ", line, chunk_size)
        if charsAtIndexMatch :
            chunksMatch = True
        if chunksMatch:
            print(i, chunks, chunk_size)
            print()
            totalInstructions += chunk_size
            totalLines = totalLines - 1
            break

print (totalInstructions)
# print("Outstanding Lines: ", totalLines)
#8119 too high
#6889 too low
# 7954 correct
# part 2 1755