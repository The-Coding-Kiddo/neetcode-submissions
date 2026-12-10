func intersection(nums1 []int, nums2 []int) []int {
	var holderArray [] int
	seen:=make(map[int]bool, len(holderArray))
	for i:=0;i < len(nums1); i++{
		for j:=0;j<len(nums2);j++{
			if nums1[i]==nums2[j]{
				if !seen[nums1[i]]{
				holderArray= append(holderArray, nums1[i])
				seen[nums1[i]]= true

				}
			}

		}

	}
	return holderArray
}
