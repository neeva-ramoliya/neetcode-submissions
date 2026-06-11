type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	output := ""
	delimeter := "&"

	for _, str := range strs {
		strLen := len(str)
		output += fmt.Sprintf("%d%s%s", strLen, delimeter, str)
		
	}

	return output
}

func (s *Solution) Decode(encoded string) []string {
	delimeter := "&"
	index := 0
	var output []string;
	fmt.Println(encoded)
	for index < len(encoded) {
		delimPos := strings.Index(encoded[index:], delimeter)

        if delimPos == -1 {
            break
        }

        absoluteDelimIdx := index + delimPos
        strLen,_ := strconv.Atoi(encoded[index:index+delimPos])

        start := absoluteDelimIdx + 1
		end := start + strLen

		// 4. Safely clip the payload portion
		output = append(output, encoded[start:end])

		// 5. Instantly jump past the processed string segment
		index = end
		
	}
	
	return output

}
