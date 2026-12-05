#import "PTStatusView.h"
#import "PTTheme.h"

@implementation PTStatusView {
    UIImageView *_symbol;
    UILabel *_text;
    UIActivityIndicatorView *_spinner;
}

- (instancetype)initWithFrame:(CGRect)frame {
    if ((self = [super initWithFrame:frame])) {
        _symbol = [UIImageView new];
        _symbol.preferredSymbolConfiguration = [UIImageSymbolConfiguration configurationWithTextStyle:UIFontTextStyleFootnote];
        _text = [PTTheme label:UIFontTextStyleFootnote weight:UIFontWeightRegular color:UIColor.secondaryLabelColor];
        _text.textAlignment = NSTextAlignmentCenter;
        _spinner = [[UIActivityIndicatorView alloc] initWithActivityIndicatorStyle:UIActivityIndicatorViewStyleMedium];
        _spinner.hidesWhenStopped = YES;
        UIStackView *row = [[UIStackView alloc] initWithArrangedSubviews:@[_spinner, _symbol, _text]];
        row.spacing = 6;
        row.alignment = UIStackViewAlignmentCenter;
        row.translatesAutoresizingMaskIntoConstraints = NO;
        [self addSubview:row];
        [NSLayoutConstraint activateConstraints:@[
            [row.centerXAnchor constraintEqualToAnchor:self.centerXAnchor],
            [row.leadingAnchor constraintGreaterThanOrEqualToAnchor:self.layoutMarginsGuide.leadingAnchor],
            [row.trailingAnchor constraintLessThanOrEqualToAnchor:self.layoutMarginsGuide.trailingAnchor],
            [row.topAnchor constraintEqualToAnchor:self.topAnchor constant:8],
            [row.bottomAnchor constraintEqualToAnchor:self.bottomAnchor constant:-4],
        ]];
        self.isAccessibilityElement = YES;
        self.accessibilityTraits = UIAccessibilityTraitStaticText;
    }
    return self;
}

- (void)showSymbol:(NSString *)symbol text:(NSString *)text tint:(UIColor *)tint busy:(BOOL)busy {
    _symbol.image = symbol && !busy ? [UIImage systemImageNamed:symbol] : nil;
    _symbol.hidden = !_symbol.image;
    _symbol.tintColor = tint;
    _text.text = text;
    if (busy) [_spinner startAnimating]; else [_spinner stopAnimating];
    self.accessibilityLabel = text;
}

@end
