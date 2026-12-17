//ff:func feature=price type=engine control=iteration dimension=1
//ff:what Evaluate: 할인 판정 + 합산 + cap 적용 + 최종 가격
package price

// Evaluate runs the discount graph and computes the final price.
func (p *Pricer) Evaluate(req *PurchaseRequest, pctx *PriceContext) (*PriceResult, error) {
	ctx := buildPriceContext(req, pctx)
	verdict, evidence, allTrace, err := p.graph.EvaluateTrace(ctx)
	if err != nil {
		return nil, err
	}
	var applied []*DiscountSpec
	totalDiscount := 0.0
	if db, ok := evidence.(*DiscountSpec); verdict > 0 && ok && db != nil {
		totalDiscount = calcDiscount(req.BasePrice, db)
		applied = append(applied, db)
	}

	if p.totalCap != nil && p.totalCap.Max > 0 && totalDiscount > p.totalCap.Max {
		totalDiscount = p.totalCap.Max
	}

	if totalDiscount > req.BasePrice {
		totalDiscount = req.BasePrice
	}

	return &PriceResult{
		BasePrice:        req.BasePrice,
		TotalDiscount:    totalDiscount,
		FinalPrice:       req.BasePrice - totalDiscount,
		AppliedDiscounts: applied,
		Trace:            allTrace,
	}, nil
}
