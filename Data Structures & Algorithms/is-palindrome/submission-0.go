func isPalindrome(s string) bool {
	clean:=[]rune{}
	for _,n:=range s{
		if unicode.IsLetter(n) || unicode.IsDigit(n){
			clean= append(clean, unicode.ToLower(n))
		}
	}
	a:=string(clean)
	for i,j:=0,len(a)-1;i<len(a)&&j>=0;i,j=i+1,j-1{
		if a[i]!=a[j]{
			return false
		}

	}
	return true
}